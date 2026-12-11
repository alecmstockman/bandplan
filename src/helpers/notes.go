package helpers

import (
	"html"
	"html/template"
	"net/url"
	"regexp"
	"strings"
)

var notesURLPattern = regexp.MustCompile(`(?i)\b(?:https?://|www\.)[^\s<>"']+`)

// LinkifyNotes escapes plain text and turns web URLs into safe hyperlinks.
func LinkifyNotes(text string) template.HTML {
	var result strings.Builder
	last := 0
	for _, match := range notesURLPattern.FindAllStringIndex(text, -1) {
		result.WriteString(html.EscapeString(text[last:match[0]]))
		label := strings.TrimRight(text[match[0]:match[1]], ".,;:!?")
		for _, pair := range [][2]string{{"(", ")"}, {"[", "]"}, {"{", "}"}} {
			for strings.HasSuffix(label, pair[1]) && strings.Count(label, pair[1]) > strings.Count(label, pair[0]) {
				label = strings.TrimSuffix(label, pair[1])
			}
		}
		href := label
		if strings.HasPrefix(strings.ToLower(href), "www.") {
			href = "https://" + href
		}
		parsed, err := url.Parse(href)
		if err == nil && parsed.Hostname() != "" && (strings.EqualFold(parsed.Scheme, "http") || strings.EqualFold(parsed.Scheme, "https")) {
			result.WriteString(`<a href="` + html.EscapeString(href) + `" target="_blank" rel="noopener noreferrer">` + html.EscapeString(label) + `</a>`)
		} else {
			result.WriteString(html.EscapeString(label))
		}
		result.WriteString(html.EscapeString(text[match[0]+len(label) : match[1]]))
		last = match[1]
	}
	result.WriteString(html.EscapeString(text[last:]))
	// Only escaped text and the controlled anchor markup above reach this output.
	return template.HTML(result.String())
}
