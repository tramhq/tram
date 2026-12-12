package drafts_test

import (
	"strings"
	"testing"

	"example.com/blog/app/models"
	"example.com/blog/app/views/drafts"
)

func TestSavedDraftNotice(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		draft      models.DraftParams
		message    string
		wantNotice bool
	}{
		{"new", models.DraftParams{}, "", false},
		{"title only", models.DraftParams{Revision: 1, Title: "Notes"}, "", true},
		{"body only", models.DraftParams{Revision: 1, Body: "First line"}, "", true},
		{"complete", models.DraftParams{Revision: 2, Title: "Notes", Body: "First line"}, "", true},
		{"invalid", models.DraftParams{Revision: 2, Body: " "}, "Enter a title or some text.", false},
		{"conflict", models.DraftParams{Revision: 2, Body: "Late edit"}, "Compare your changes.", false},
		{"cleared", models.DraftParams{Revision: 3}, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page, err := drafts.Index("", tc.draft, models.Draft{}, tc.message).Content()
			if err != nil {
				t.Fatal(err)
			}
			before, _, ok := strings.Cut(page, "<form")
			if !ok {
				t.Fatal("missing editor")
			}
			const link = `href="/publications"`
			const notice = "Saved privately."
			if !tc.wantNotice {
				if strings.Contains(page, notice) || strings.Contains(page, link) {
					t.Fatal("unexpected confirmation or review link")
				}
				return
			}
			if !strings.Contains(before, notice) || !strings.Contains(before, link) || strings.Count(page, link) != 1 {
				t.Fatal("want a save confirmation and a single review link above the editor")
			}
		})
	}
}
