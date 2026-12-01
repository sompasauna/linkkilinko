package preview

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// wordJoiner is an invisible character that stops Telegram from recognising
// the hashtag or mention it is inserted into, without changing how it reads.
const wordJoiner = "\u2060"

// facebookStatsPrefix matches the engagement counters Facebook prepends to
// og:title, such as "24K views · 744 reactions | ".
var facebookStatsPrefix = regexp.MustCompile(`^\d[\d.,]*\s*[KkMmBb]?\s+\pL+(?:\s*·\s*\d[\d.,]*\s*[KkMmBb]?\s+\pL+)*\s*\|\s*`)

// ForDisplay returns metadata cleaned for quoting in a chat message. It drops
// Facebook's engagement counters from titles, omits a description the title
// already contains (or a title the description contains), and neutralises
// hashtags and @mentions so third-party page text cannot create Telegram
// searches or mention chat members.
func (m Metadata) ForDisplay() Metadata {
	display := m
	if isFacebookHost(m.Host) {
		display.Title = facebookStatsPrefix.ReplaceAllString(strings.TrimSpace(display.Title), "")
	}
	display.SiteName = strings.TrimSpace(display.SiteName)
	display.Title = strings.TrimSpace(display.Title)
	display.Description = strings.TrimSpace(display.Description)
	title, description := strings.ToLower(display.Title), strings.ToLower(display.Description)
	switch {
	case description == "":
	case title == "":
	case strings.Contains(title, description):
		display.Description = ""
	case strings.Contains(description, title):
		display.Title = ""
	}
	display.SiteName = neutralizeEntities(display.SiteName)
	display.Title = neutralizeEntities(display.Title)
	display.Description = neutralizeEntities(display.Description)
	return display
}

func isFacebookHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	for _, domain := range []string{"facebook.com", "fb.com", "fb.watch"} {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

// neutralizeEntities inserts a word joiner after each '#' or '@' that starts a
// word and is followed by a word character. A '@' inside a word, as in an
// email address, is left alone because Telegram does not treat it as a mention.
func neutralizeEntities(text string) string {
	var out strings.Builder
	var previous rune
	for index, current := range text {
		out.WriteRune(current)
		if (current == '#' || current == '@') && !isWordRune(previous) {
			next, _ := utf8.DecodeRuneInString(text[index+utf8.RuneLen(current):])
			if isWordRune(next) {
				out.WriteString(wordJoiner)
			}
		}
		previous = current
	}
	return out.String()
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
