package main

import (
	"fmt"
	"log"
	"os"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"docker_mirror_tui/pages"
	"docker_mirror_tui/utils"
)

type tab struct {
	title   string
	content string
}

type model struct {
	mirrorListPage pages.MirrorListPage
	previewPage    pages.ConfigPreviewPage
	selected       []utils.Mirror
	showResult     bool
	width          int
	height         int
	activeTab      int
	tabs           []tab
	showPopup      bool
	popupMessage   string
	spinner        spinner.Model
	darkMode       bool
}

func (m model) Init() tea.Cmd {
	r := lipgloss.NewRenderer(os.Stdout)
	m.darkMode = r.HasDarkBackground()
	return m.spinner.Tick
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		cmd := m.mirrorListPage.Update(msg)
		return m, cmd
	case tea.KeyMsg:
		if m.showResult {
			if msg.Type == tea.KeyEsc {
				m.showResult = false
				return m, nil
			}
			return m, tea.Quit
		}

		if m.showPopup {
			if msg.Type == tea.KeyEnter || msg.Type == tea.KeyEsc {
				m.showPopup = false
				m.popupMessage = ""
			}
			return m, nil
		}

		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		case tea.KeyRunes:
			if string(msg.Runes) == "r" || string(msg.Runes) == "R" {
				if !m.mirrorListPage.IsTestingRTT() && m.activeTab == 0 {
					return m, m.mirrorListPage.StartRTTTest()
				}
			}
		case tea.KeyTab, tea.KeyRight:
			if m.activeTab < len(m.tabs)-1 {
				m.activeTab++
				if m.activeTab == 1 {
					preview, err := utils.GetMockConfigPreview("mock.json")
					if err == nil {
						m.previewPage.Update(preview)
					}
				}
			} else {
				m.activeTab = 0
			}
		case tea.KeyLeft:
			if m.activeTab > 0 {
				m.activeTab--
				if m.activeTab == 1 {
					preview, err := utils.GetMockConfigPreview("mock.json")
					if err == nil {
						m.previewPage.Update(preview)
					}
				}
			} else {
				m.activeTab = len(m.tabs) - 1
			}
		case tea.KeyEnter:
			if m.activeTab == 0 {
				m.selected = m.mirrorListPage.GetSelectedMirrors()

				if len(m.selected) > 0 {
					var urls []string
					for _, mirror := range m.selected {
						urls = append(urls, mirror.URL)
					}

					err := utils.UpdateRegistryMirrors("mock.json", urls)
					if err != nil {
						m.popupMessage = fmt.Sprintf("更新mock.json失败: %v", err)
						m.showPopup = true
					} else {
						preview, err := utils.GetMockConfigPreview("mock.json")
						if err == nil {
							m.previewPage.Update(preview)
						}
						m.popupMessage = fmt.Sprintf("成功更新 %d 个镜像源", len(m.selected))
						m.showPopup = true
						m.activeTab = 1
					}
				} else {
					m.showResult = true
				}
			}
		}
		cmd := m.mirrorListPage.Update(msg)
		if cmd != nil {
			return m, cmd
		}
	case pages.RttTestMsg:
		cmd := m.mirrorListPage.Update(msg)
		if cmd != nil {
			return m, cmd
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

func (m model) View() string {
	if m.showResult {
		return m.renderResults()
	}
	if m.showPopup {
		return m.renderPopup()
	}
	return m.renderTabs()
}

func (m model) renderTabs() string {
	var tabs []string
	for i, tab := range m.tabs {
		if i == m.activeTab {
			tabs = append(tabs, pages.ActiveTabStyle.Render(tab.title))
		} else {
			tabs = append(tabs, pages.TabStyle.Render(tab.title))
		}
	}

	tabRow := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)

	var content string
	if m.activeTab == 0 {
		content = m.mirrorListPage.Render()
	} else if m.activeTab == 1 {
		content = m.previewPage.Render()
	}

	return tabRow + "\n\n" + content
}

func (m model) renderPopup() string {
	return pages.PopupStyle.Render(m.popupMessage) + "\n\n" +
		pages.HelpStyle.Render("按 Enter 或 ESC 关闭")
}

func (m model) renderResults() string {
	if len(m.selected) == 0 {
		content := "未选择任何镜像源"
		return pages.ResultStyle.Render(content) + "\n\n" + pages.HelpStyle.Render("按 ESC 返回，按任意键退出")
	}

	var content string
	for i, mirror := range m.selected {
		content += fmt.Sprintf("%d. %s\n", i+1, mirror.Name)
		content += fmt.Sprintf("   URL: %s\n", mirror.URL)
		content += fmt.Sprintf("   Country: %s\n\n", mirror.Country)
	}

	return pages.ResultStyle.Render(content) + "\n\n" + pages.HelpStyle.Render("按 ESC 返回，按任意键退出")
}

func main() {
	mirrors, err := utils.LoadMirrors("mirrors.yaml")
	if err != nil {
		log.Fatalf("加载镜像源失败: %v", err)
	}

	if len(mirrors) == 0 {
		log.Fatal("镜像源列表为空")
	}

	items := make([]pages.ListItem, len(mirrors))
	for i, mirror := range mirrors {
		items[i] = pages.ListItem{Mirror: mirror, Checked: false, RTT: "未测试"}
	}

	mockPreview, _ := utils.GetMockConfigPreview("mock.json")
	if mockPreview == "" {
		mockPreview = "无法读取 mock.json 文件"
	}

	tabs := []tab{
		{title: "镜像源列表", content: "list"},
		{title: "配置预览", content: "preview"},
	}

	m := model{
		mirrorListPage: pages.NewMirrorListPage(items),
		previewPage:    pages.NewConfigPreviewPage(mockPreview),
		width:          80,
		height:         20,
		activeTab:      0,
		tabs:           tabs,
		showPopup:      false,
		popupMessage:   "",
	}

	// Initialize spinner
	if impl, ok := m.mirrorListPage.(*pages.MirrorListPageImpl); ok {
		impl.Spinner.Spinner = spinner.Dot
	}

	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Printf("程序运行错误: %v\n", err)
		os.Exit(1)
	}

	if len(m.selected) > 0 {
		fmt.Println("\n已选择的镜像源：")
		for i, mirror := range m.selected {
			fmt.Printf("%d. %s (%s)\n", i+1, mirror.Name, mirror.Country)
			fmt.Printf("   URL: %s\n", mirror.URL)
		}
	} else {
		fmt.Println("\n未选择任何镜像源")
	}
}
