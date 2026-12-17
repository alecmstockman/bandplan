package checklists

import (
	"bandplan/src/helpers"
	"bandplan/src/models"
	"html"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestChecklistBackNavigation(t *testing.T) {
	t.Chdir("../..")
	tmpl := helpers.HelperParseTemplates()
	show := "show-1"
	checklist := models.Checklist{
		ChecklistID: "list", EventID: &show,
		Items: []models.ChecklistItem{{ItemID: "item", ChecklistID: "list"}},
	}
	for _, view := range []string{"active", "completed", "templates"} {
		var out strings.Builder
		data := models.ChecklistsPageData{View: view, Checklists: []models.Checklist{checklist}}
		if err := tmpl.ExecuteTemplate(&out, "checklists.html", data); err != nil {
			t.Fatal(err)
		}
		want := "/checklist?checklist-id=list&return=" + url.QueryEscape("/checklists?view="+view)
		if !strings.Contains(html.UnescapeString(out.String()), want) {
			t.Errorf("missing checklist link for %s", view)
		}
	}
	for origin, want := range map[string]string{
		"":                           "/checklists",
		"//example.com":              "/checklists",
		"/event?event-id=show-1":     "/event?event-id=show-1",
		"/checklists?view=completed": "/checklists?view=completed",
	} {
		r := httptest.NewRequest("GET", "/checklist?checklist-id=list&return="+url.QueryEscape(origin), nil)
		var out strings.Builder
		data := models.ChecklistPageData{Checklist: checklist, BackURL: checklistBackURL(r)}
		if err := tmpl.ExecuteTemplate(&out, "checklist.html", data); err != nil {
			t.Fatal(err)
		}
		page := html.UnescapeString(out.String())
		if !strings.Contains(page, `href="`+want+`"`) {
			t.Errorf("missing back link to %q", want)
		}
		_, action, found := strings.Cut(page, `action="/checklist/item/complete?`)
		if !found {
			t.Fatal("missing completion form")
		}
		query, _, _ := strings.Cut(action, `"`)
		post := httptest.NewRequest("POST", "/checklist/item/complete?"+query, nil)
		redirect := httptest.NewRequest("GET", checklistDetailURL(post, "list"), nil)
		if got := checklistBackURL(redirect); got != want {
			t.Errorf("after completion: got %q, want %q", got, want)
		}
	}
}
