package pages

import (
	"fmt"

	"docker_mirror_tui/utils"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Mirror defines the mirror source structure
type Mirror = utils.Mirror

// MirrorListPage defines the interface for mirror list page
type MirrorListPage interface {
	Update(msg tea.Msg) tea.Cmd
	Render() string
	GetSelectedMirrors() []Mirror
	StartRTTTest() tea.Cmd
	IsTestingRTT() bool
}

// ListItem represents a mirror item in the list
type ListItem struct {
	Mirror  Mirror
	Checked bool
	RTT     string
}

// RttTestMsg represents a message for RTT test completion
type RttTestMsg struct {
	Results []utils.MirrorWithRTT
}

// MirrorListPageImpl implements the MirrorListPage interface
type MirrorListPageImpl struct {
	Mirrors      []ListItem
	Cursor       int
	IsTesting    bool
	TotalMirrors int
	Spinner      spinner.Model
}

// NewMirrorListPage creates a new mirror list page
func NewMirrorListPage(mirrors []ListItem) MirrorListPage {
	return &MirrorListPageImpl{
		Mirrors:      mirrors,
		Cursor:       0,
		IsTesting:    false,
		TotalMirrors: len(mirrors),
		Spinner:      spinner.New(),
	}
}

// Update handles updates for the mirror list page
func (p *MirrorListPageImpl) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		p.Spinner, cmd = p.Spinner.Update(msg)
		return cmd
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyUp:
			if p.Cursor > 0 {
				p.Cursor--
			}
		case tea.KeyDown:
			if p.Cursor < len(p.Mirrors)-1 {
				p.Cursor++
			}
		case tea.KeySpace:
			if len(p.Mirrors) > 0 {
				p.Mirrors[p.Cursor].Checked = !p.Mirrors[p.Cursor].Checked
			}
		}
	case RttTestMsg:
		p.IsTesting = false
		var newItems []ListItem
		for _, result := range msg.Results {
			newItems = append(newItems, ListItem{
				Mirror:  result.Mirror,
				Checked: false,
				RTT:     result.RTT,
			})
		}
		p.Mirrors = newItems
		p.Cursor = 0
	}
	return nil
}

// Render renders the mirror list page
func (p *MirrorListPageImpl) Render() string {
	var content string

	if p.IsTesting {
		spinnerText := SpinnerStyle.Render(p.Spinner.View())
		progressText := fmt.Sprintf("正在测试 %d 个镜像源...", p.TotalMirrors)
		content = spinnerText + " " + progressText + "\n\n"
	}

	var items []string
	for i, item := range p.Mirrors {
		var itemText string
		if item.Checked {
			itemText = "✓ " + item.Mirror.Name
		} else {
			itemText = "  " + item.Mirror.Name
		}

		itemText += fmt.Sprintf(" (%s)", item.Mirror.Country)

		rttColor := lipgloss.AdaptiveColor{Light: "#CC0000", Dark: "#FF0000"}
		if item.RTT != "Timeout" && item.RTT != "N/A" {
			rttColor = lipgloss.AdaptiveColor{Light: "#006600", Dark: "#00FF00"}
		}
		rttStyle := lipgloss.NewStyle().Foreground(rttColor)
		rttText := rttStyle.Render(fmt.Sprintf(" [%s]", item.RTT))

		itemText += rttText

		if i == p.Cursor {
			itemText = SelectedStyle.Render(itemText)
		} else if item.Checked {
			itemText = CheckedStyle.Render(itemText)
		} else {
			itemText = ItemStyle.Render(itemText)
		}

		items = append(items, itemText)
	}

	listContent := ""
	for _, item := range items {
		listContent += item + "\n"
	}

	content += listContent

	helpText := HelpStyle.Render("↑: 上移  ↓: 下移  空格: 选择  回车: 确认  R: 测试延迟  Esc: 退出")

	return content + "\n\n" + helpText
}

// GetSelectedMirrors returns the selected mirrors
func (p *MirrorListPageImpl) GetSelectedMirrors() []Mirror {
	var selected []Mirror
	for _, item := range p.Mirrors {
		if item.Checked {
			selected = append(selected, item.Mirror)
		}
	}
	return selected
}

// StartRTTTest starts the RTT test for all mirrors
func (p *MirrorListPageImpl) StartRTTTest() tea.Cmd {
	p.IsTesting = true
	p.TotalMirrors = len(p.Mirrors)
	return func() tea.Msg {
		return testAllMirrorsRTT(p.Mirrors)
	}
}

// IsTestingRTT returns whether the RTT test is running
func (p *MirrorListPageImpl) IsTestingRTT() bool {
	return p.IsTesting
}

// testAllMirrorsRTT is a placeholder function for testing all mirrors RTT
func testAllMirrorsRTT(mirrors []ListItem) tea.Msg {
	// Convert []ListItem to []utils.Mirror for testing
	var utilsMirrors []utils.Mirror
	for _, item := range mirrors {
		utilsMirrors = append(utilsMirrors, item.Mirror)
	}

	// Test mirrors using utils package
	testResults := utils.TestMirrorsRTT(utilsMirrors)

	// Sort results using utils package
	sortedResults := utils.SortMirrorsByRTT(testResults)

	return RttTestMsg{
		Results: sortedResults,
	}
}
