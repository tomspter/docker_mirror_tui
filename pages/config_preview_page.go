package pages

import (
	"bytes"
	"strings"

	"github.com/alecthomas/chroma/v2/quick"
)

// ConfigPreviewPage defines the interface for config preview page
type ConfigPreviewPage interface {
	Update(mockPreview string)
	Render() string
}

// ConfigPreviewPageImpl implements the ConfigPreviewPage interface
type ConfigPreviewPageImpl struct {
	MockPreview string
}

// NewConfigPreviewPage creates a new config preview page
func NewConfigPreviewPage(mockPreview string) ConfigPreviewPage {
	return &ConfigPreviewPageImpl{
		MockPreview: mockPreview,
	}
}

// Update updates the mock preview content
func (p *ConfigPreviewPageImpl) Update(mockPreview string) {
	p.MockPreview = mockPreview
}

// Render renders the config preview page
func (p *ConfigPreviewPageImpl) Render() string {
	title := "Mock.json 预览"
	highlightedJSON := formatJSONWithHighlighting(p.MockPreview)
	previewContent := PreviewStyle.Render(highlightedJSON)
	helpText := HelpStyle.Render("←→: 切换  Esc: 退出")

	return title + "\n\n" + previewContent + "\n\n" + helpText
}

// formatJSONWithHighlighting formats JSON content with syntax highlighting
func formatJSONWithHighlighting(jsonContent string) string {
	if strings.TrimSpace(jsonContent) == "" {
		return "无JSON内容"
	}

	var buf bytes.Buffer

	// Use github-dark style for consistent appearance

	err := quick.Highlight(&buf, jsonContent, "json", "terminal256", "github-dark")
	if err != nil {
		return jsonContent
	}

	return buf.String()
}
