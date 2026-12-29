package issue_detail

import (
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"testing"
)

func TestIssueDetailThemeRetainsExistingDescriptionAndEditors(t *testing.T) {
	old := styles.CurrentTheme()
	t.Cleanup(func() { _ = styles.ApplyTheme(old) })
	_ = styles.ApplyTheme(styles.DefaultTheme)
	detail := NewIssueDetailWithClient(&api.Client{})
	detail.descriptionEditor.SetValue("draft description\nsecond line")
	detail.descriptionEditor.Focus()
	detail.descriptionEditor.SetCursor(4)
	detail.titleEditor.SetValue("draft title")
	detail.commentInput.SetValue("draft comment")
	detail.editMode = "description"
	detail.scrollOffset = 7
	editorLine, editorColumn := detail.descriptionEditor.Line(), detail.descriptionEditor.LineInfo().ColumnOffset
	if err := styles.ApplyTheme("catppuccin-latte"); err != nil {
		t.Fatal(err)
	}
	detail.View()
	if detail.descriptionEditor.Value() != "draft description\nsecond line" || !detail.descriptionEditor.Focused() || detail.descriptionEditor.Line() != editorLine || detail.descriptionEditor.LineInfo().ColumnOffset != editorColumn || detail.titleEditor.Value() != "draft title" || detail.commentInput.Value() != "draft comment" || detail.editMode != "description" || detail.scrollOffset != 7 {
		t.Fatal("theme reset retained issue editor state")
	}
	if detail.descriptionEditor.FocusedStyle.Text.GetForeground() != styles.ColorText || detail.descriptionEditor.Cursor.Style.GetForeground() != styles.ColorMauve || detail.spinner.Style.GetForeground() != styles.ColorMauve {
		t.Fatal("retained description/spinner colors did not refresh")
	}
}
