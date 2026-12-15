package handlers

import (
	"bandplan/internal/auth"
	"bandplan/src/helpers"
	"bandplan/src/models"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTodoItemAssignmentVisibility(t *testing.T) {
	t.Chdir("../..")
	tmpl := helpers.HelperParseTemplates()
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
	if err := loadToDoItemAssignees(t.Context(), list, "band", items, nil); err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if len(item.AssigneeIDs) != 1 || !item.AssigneeIDs[owner] {
			t.Errorf("expected only owner, got %v", item.AssigneeIDs)
		}
	}
}

func TestHandlerToDoListDeleteMissingAuthContext(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/todo/delete", nil)
	recorder := httptest.NewRecorder()

	handler := Handler{}
	handler.HandlerToDoListDelete(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusInternalServerError {
		t.Errorf("status code = %d; want %d", response.StatusCode, http.StatusInternalServerError)
	}
}

func TestHandlerToDoListDeleteMissingListID(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/todo/delete", nil)
	request = request.WithContext(auth.WithContext(request.Context(), AuthContext{}))
	recorder := httptest.NewRecorder()

	handler := Handler{}
	handler.HandlerToDoListDelete(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("status code = %d; want %d", response.StatusCode, http.StatusBadRequest)
	}
}
