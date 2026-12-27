package service

import (
	"strings"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
)

func TestValidateContentFields_EachKind(t *testing.T) {
	const url = "https://example.test/photo.jpg"

	for _, tc := range []struct {
		name, kind, title, body, url string
		valid                        bool
	}{
		{"post", models.ContentKindPost, "Title", "Body", "", true},
		{"post without title", models.ContentKindPost, "  ", "Body", "", false},
		{"post without body", models.ContentKindPost, "Title", "", "", true},
		{"review", models.ContentKindReview, "Title", "Body", "", true},
		{"review without title", models.ContentKindReview, "", "Body", "", false},
		{"tip", models.ContentKindTip, "Title", "Body", "", true},
		{"tip without title", models.ContentKindTip, "", "Body", "", false},
		{"photo", models.ContentKindPhoto, "", "", url, true},
		{"photo without url", models.ContentKindPhoto, "Title", "Body", "", false},
		{"note may be empty", models.ContentKindNote, "", "", "", true},
		{"comment", models.ContentKindComment, "", "Body", "", true},
		{"comment without body", models.ContentKindComment, "", "", "", false},
		{"comment with title", models.ContentKindComment, "Title", "Body", "", false},
		{"comment with url", models.ContentKindComment, "", "Body", url, false},
		{"longest title in Persian", models.ContentKindPost, strings.Repeat("س", maxTitleLen), "Body", "", true},
		{"title too long", models.ContentKindPost, strings.Repeat("س", maxTitleLen+1), "Body", "", false},
		{"unknown kind", "poll", "Title", "Body", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := validateContentFields(tc.kind, tc.title, tc.body, tc.url)
			if tc.valid {
				requireNoError(t, err)
			} else {
				requireErrorIs(t, err, ErrInvalid)
			}
		})
	}

	title, body, _, err := validateContentFields(models.ContentKindPost, "  Title ", " Body\n", "")
	requireNoError(t, err)
	// The body keeps its spaces and lines as the person wrote them.
	if title != "Title" || body != " Body\n" {
		t.Fatalf("title = %q, body = %q; want only the title trimmed", title, body)
	}
}
