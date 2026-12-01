package preview_test

import (
	"testing"

	"github.com/sompasauna/linkkilinko/pkg/core/preview"
)

const testWordJoiner = "\u2060"

func TestMetadataForDisplay(t *testing.T) {
	t.Parallel()
	const caption = "Pekka built the first mökki. No neighbours. #pekka #finland"
	tests := []struct {
		name  string
		input preview.Metadata
		want  preview.Metadata
	}{
		{
			name: "facebook reel drops counters, duplicate caption and links no tags",
			input: preview.Metadata{
				Host:        "www.facebook.com",
				Title:       "24K views · 744 reactions | " + caption + " | Pekka",
				Description: caption,
			},
			want: preview.Metadata{
				Host:  "www.facebook.com",
				Title: "Pekka built the first mökki. No neighbours. #" + testWordJoiner + "pekka #" + testWordJoiner + "finland | Pekka",
			},
		},
		{
			name:  "counter-like titles elsewhere are kept",
			input: preview.Metadata{Host: testExampleHost, Title: "10 best saunas | Example"},
			want:  preview.Metadata{Host: testExampleHost, Title: "10 best saunas | Example"},
		},
		{
			name:  "description containing the title replaces it",
			input: preview.Metadata{Title: "Sauna", Description: "Sauna opening hours"},
			want:  preview.Metadata{Description: "Sauna opening hours"},
		},
		{
			name:  "mentions are neutralised but email addresses are not",
			input: preview.Metadata{Title: "Ask @sompa", Description: "Write to info@example.com"},
			want:  preview.Metadata{Title: "Ask @" + testWordJoiner + "sompa", Description: "Write to info@example.com"},
		},
		{
			name:  "lone symbols are left alone",
			input: preview.Metadata{Title: "Sauna # 1 @ noon"},
			want:  preview.Metadata{Title: "Sauna # 1 @ noon"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.input.ForDisplay(); got != tt.want {
				t.Fatalf("ForDisplay() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
