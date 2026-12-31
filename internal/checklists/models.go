package checklists

import "bandplan/internal/models"

type ChecklistItemPage struct {
	BackURL             string
	CSRFToken           string
	RelatedReturnURL    string
	User                models.User
	Band                models.Band
	Item                models.ChecklistItem
	IsPersonalChecklist bool
	IsTemplateChecklist bool
	Songs               []models.Song
	Setlists            []models.Setlist
	Events              []models.Event
	Members             []models.User
}

type ChecklistsPageData struct {
	View          string
	CSRFToken     string
	User          models.User
	Band          models.Band
	Checklists    []models.Checklist
	Notifications []models.Notification
}

type ChecklistPageData struct {
	CSRFToken string
	BackURL   string
	User      models.User
	Band      models.Band
	Checklist models.Checklist
	Songs     []models.Song
	Setlists  []models.Setlist
	Events    []models.Event
	Members   []models.User
}

type ChecklistCreatePageData struct {
	BackURL          string
	SourceTemplateID string
	CSRFToken        string
	User             models.User
	Band             models.Band
	Checklist        models.Checklist
	Songs            []models.Song
	Setlists         []models.Setlist
	Events           []models.Event
	Members          []models.User
	Notifications    []models.Notification
}

type ChecklistInfoPageData struct {
	User             models.User
	Band             models.Band
	Checklist        models.Checklist
	AssigneeLabel    string
	Songs            []models.Song
	Setlists         []models.Setlist
	Events           []models.Event
	BackURL          string
	RelatedReturnURL string
	Notifications    []models.Notification
}
