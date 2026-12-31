package checklists

import (
	"bandplan/internal/models"
	"bandplan/internal/pages"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"
)

func checklistBackURL(r *http.Request) string {
	return pages.InternalBackURL(r.URL.Query().Get("return"), "/checklists")
}

func checklistDetailURL(r *http.Request, checklistID string) string {
	query := url.Values{"checklist-id": {checklistID}, "return": {checklistBackURL(r)}}
	return "/checklist?" + query.Encode()
}

func optionalChecklistValue(r *http.Request, field string) *string {
	value := strings.TrimSpace(r.FormValue(field))
	if value == "" || value == "none" {
		return nil
	}
	return &value
}

func parseNewTemplateItems(r *http.Request) ([]models.ChecklistItem, error) {
	names := r.PostForm["template-item-name"]
	bodies := r.PostForm["template-item-description"]
	if len(names) != len(bodies) {
		return nil, errors.New("Invalid template items")
	}
	items := make([]models.ChecklistItem, 0, len(names))
	for i, name := range names {
		name = strings.TrimSpace(name)
		body := strings.TrimSpace(bodies[i])
		if name == "" && body == "" {
			continue
		}
		if name == "" {
			return nil, fmt.Errorf("Item %d needs a name", i+1)
		}
		if utf8.RuneCountInString(name) > 120 {
			return nil, fmt.Errorf("Item %d name is too long", i+1)
		}
		items = append(items, models.ChecklistItem{Name: name, Body: body, Position: len(items)})
	}
	return items, nil
}
