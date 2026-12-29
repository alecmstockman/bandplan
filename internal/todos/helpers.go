package todos

import (
	"bandplan/internal/models"
	"fmt"
	"strings"
)

func assigneeMapsEqual(left, right map[string]bool) bool {
	if len(left) != len(right) {
		return false
	}
	for assigneeID := range left {
		if !right[assigneeID] {
			return false
		}
	}
	return true
}

func todoAssigneeLabel(assigneeIDs map[string]bool, members []models.User) string {
	if len(assigneeIDs) == 0 {
		return "Band"
	}
	if len(assigneeIDs) > 1 {
		return fmt.Sprintf("%d members", len(assigneeIDs))
	}
	for _, member := range members {
		if assigneeIDs[member.UserID] {
			return member.DisplayName
		}
	}
	return "Unavailable"
}

func normalizeTodoItemAssignees(rawIDs []string) []string {
	assigneeIDs := []string{}
	seenAssigneeIDs := make(map[string]bool)
	for _, rawID := range rawIDs {
		assigneeID := strings.TrimSpace(rawID)
		if assigneeID == "" || seenAssigneeIDs[assigneeID] {
			continue
		}
		seenAssigneeIDs[assigneeID] = true
		assigneeIDs = append(assigneeIDs, assigneeID)
	}
	return assigneeIDs
}

func bandItemAssigneeIDs(list models.ToDoList, rawIDs []string) []string {
	if list.BandID == nil {
		return nil
	}
	return normalizeTodoItemAssignees(rawIDs)
}
