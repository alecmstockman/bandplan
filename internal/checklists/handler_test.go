package checklists

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChecklistsHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method string
		path   string
		handle http.HandlerFunc
	}{
		{http.MethodGet, "/checklists", handler.ChecklistsPage},
		{http.MethodGet, "/checklists/create", handler.Create},
		{http.MethodPost, "/checklist/add", handler.Add},
		{http.MethodGet, "/checklist", handler.Page},
		{http.MethodGet, "/checklist/info", handler.Info},
		{http.MethodGet, "/checklist/edit", handler.Edit},
		{http.MethodPost, "/checklist/update", handler.Update},
		{http.MethodPost, "/checklist/duplicate", handler.Duplicate},
		{http.MethodPost, "/checklist/delete", handler.Delete},
		{http.MethodPost, "/checklist/item/add", handler.ItemAdd},
		{http.MethodGet, "/checklist/item/edit", handler.ItemEdit},
		{http.MethodPost, "/checklist/item/update", handler.ItemUpdate},
		{http.MethodPost, "/checklist/item/complete", handler.ItemComplete},
		{http.MethodPost, "/checklist/item/reopen", handler.ItemReopen},
		{http.MethodPost, "/checklist/reset", handler.ChecklistReset},
	}

	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			recorder := httptest.NewRecorder()

			test.handle(recorder, request)

			if recorder.Code != http.StatusInternalServerError {
				t.Errorf("status code = %d; want %d", recorder.Code, http.StatusInternalServerError)
			}
		})
	}
}
