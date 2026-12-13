package services

import (
	"bandplan/src/database"
	"bandplan/src/models"
	"errors"
	"fmt"
)

func validateEventChecklistTemplates(attachments []models.EventChecklistTemplate, userID, bandID string) error {
	if len(attachments) > 32 {
		return &EventValidationError{Field: "event-checklist-template", Message: "At most 32 checklist templates can be added at once"}
	}
	for _, attachment := range attachments {
		if len([]rune(attachment.Name)) > 120 {
			return &EventValidationError{Field: "event-checklist-name", Message: "Checklist name is too long"}
		}
		template, err := database.ChecklistListsTableGetChecklistByID(attachment.TemplateID, userID, bandID)
		if errors.Is(err, database.ErrChecklistNotFound) ||
			(err == nil && (!template.IsTemplate || template.BandID == nil || *template.BandID != bandID)) {
			return &EventValidationError{Field: "event-checklist-template", Message: "Choose a band checklist template"}
		}
		if err != nil {
			return fmt.Errorf("validate event checklist template: %w", err)
		}
	}
	return nil
}
