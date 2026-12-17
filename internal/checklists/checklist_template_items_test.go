package checklists

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestParseNewTemplateItems(t *testing.T) {
	for _, test := range []struct {
		name    string
		names   []string
		bodies  []string
		count   int
		invalid bool
	}{
		{name: "empty"},
		{name: "blank rows", names: []string{" ", "Zebra", "Apple"}, bodies: []string{" ", " First ", ""}, count: 2},
		{name: "missing name", names: []string{""}, bodies: []string{"Description"}, invalid: true},
		{name: "long name", names: []string{strings.Repeat("界", 121)}, bodies: []string{""}, invalid: true},
		{name: "unicode name", names: []string{strings.Repeat("界", 120)}, bodies: []string{""}, count: 1},
		{name: "mismatched fields", names: []string{"Item"}, invalid: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			form := url.Values{"template-item-name": test.names, "template-item-description": test.bodies}
			r := httptest.NewRequest("POST", "/checklist/add", strings.NewReader(form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			items, err := parseNewTemplateItems(r)
			if (err != nil) != test.invalid {
				t.Fatalf("error = %v, want invalid %v", err, test.invalid)
			}
			if len(items) != test.count {
				t.Fatalf("item count = %d, want %d", len(items), test.count)
			}
			for i, item := range items {
				if item.Position != i {
					t.Errorf("position = %d, want %d", item.Position, i)
				}
			}
			if test.name == "blank rows" && (items[0].Name != "Zebra" || items[0].Body != "First" || items[1].Name != "Apple") {
				t.Error("item order or whitespace trimming incorrect")
			}
		})
	}
}
