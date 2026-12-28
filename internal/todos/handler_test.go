package todos

import (
	"bandplan/internal/auth"
	"bandplan/internal/models"
	"bandplan/internal/templates"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTodoItemAssignmentVisibility(t *testing.T) {
	t.Chdir("../..")
	tmpl := templates.Parse()
	owner, band := "owner", "band"
	for _, personal := range []bool{true, false} {
		list := models.ToDoList{BandID: &band}
		if personal {
			list = models.ToDoList{UserID: &owner}
		}
		members := []models.User{{UserID: owner, DisplayName: "Owner"}}
		item := models.ToDoItemPage{IsPersonalList: personal, Members: members}
		for name, data := range map[string]any{
			"todo.html":        models.ToDoListPage{List: list, View: models.TodoViewAll, Members: members},
			"todo_item_edit":   item,
			"todo_item_update": item,
			"todo-item.html":   item,
		} {
			var out strings.Builder
			if err := tmpl.ExecuteTemplate(&out, name, data); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out.String(), "Assigned To:") == personal {
				t.Errorf("%s: wrong assignment visibility for personal=%t", name, personal)
			}
			if name == "todo.html" || name == "todo_item_edit" {
				if strings.Contains(out.String(), "todo-item-assignee-user-id") == personal {
					t.Errorf("%s: wrong picker visibility for personal=%t", name, personal)
				}
			}
		}
	}
}

func TestPersonalTodoItemsInheritOwner(t *testing.T) {
	owner := "owner"
	list := models.ToDoList{UserID: &owner}
	r := httptest.NewRequest(http.MethodPost, "/todo", nil)
	r.PostForm = map[string][]string{"todo-item-assignee-user-id": {"other"}}
	if ids := postedBandItemAssignees(r, list); len(ids) != 0 {
		t.Fatalf("accepted band assignments on personal list: %v", ids)
	}
	items := []models.ToDoItem{{}, {AssigneeIDs: map[string]bool{"other": true}}}
	if err := (Service{}).loadToDoItemAssignees(t.Context(), list, "band", items, nil); err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if len(item.AssigneeIDs) != 1 || !item.AssigneeIDs[owner] {
			t.Errorf("expected only owner, got %v", item.AssigneeIDs)
		}
	}
}

func TestTodosHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method string
		path   string
		handle http.HandlerFunc
	}{
		{http.MethodGet, "/todos", handler.ListsPage},
		{http.MethodGet, "/todo", handler.Active},
		{http.MethodGet, "/todo/all", handler.All},
		{http.MethodGet, "/todo/active", handler.Active},
		{http.MethodGet, "/todo/completed", handler.Completed},
		{http.MethodGet, "/todo/create", handler.CreatePage},
		{http.MethodPost, "/todo/add", handler.ListAdd},
		{http.MethodGet, "/todo/info", handler.Info},
		{http.MethodGet, "/todo/edit", handler.ListEdit},
		{http.MethodPost, "/todo/update", handler.ListUpdate},
		{http.MethodPost, "/todo/delete", handler.ListDelete},
		{http.MethodPost, "/todo/item/add", handler.ItemAdd},
		{http.MethodGet, "/todo/item/edit", handler.ItemEdit},
		{http.MethodPost, "/todo/item/update", handler.ItemUpdate},
		{http.MethodPost, "/todo/item/complete", handler.ItemComplete},
		{http.MethodPost, "/todo/item/reopen", handler.ItemReopen},
		{http.MethodGet, "/todo/item/page", handler.ItemPage},
		{http.MethodPost, "/todo/item/delete", handler.ItemDelete},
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

func TestHandlerToDoListDeleteMissingListID(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/todo/delete", nil)
	request = request.WithContext(auth.WithContext(request.Context(), auth.Context{}))
	recorder := httptest.NewRecorder()

	handler := Handler{}
	handler.ListDelete(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("status code = %d; want %d", response.StatusCode, http.StatusBadRequest)
	}
}
