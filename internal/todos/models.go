package todos

import "bandplan/internal/models"

type ToDoItemPage struct {
	IsPersonalList   bool
	CSRFToken        string
	BackURL          string
	ReturnTo         string
	RelatedReturnURL string
	User             models.User
	Band             models.Band
	Item             models.ToDoItem
	AssigneeIDs      map[string]bool
	Songs            []models.Song
	Setlists         []models.Setlist
	Events           []models.Event
	Members          []models.User
	Notifications    []models.Notification
}

type TodoListView string

const (
	TodoViewAll       TodoListView = "todo-all"
	TodoViewActive    TodoListView = "todo-active"
	TodoViewCompleted TodoListView = "todo-completed"
)

type ToDoListPage struct {
	CSRFToken string
	BackURL   string
	View      TodoListView
	User      models.User
	Band      models.Band
	List      models.ToDoList
	Songs     []models.Song
	Setlists  []models.Setlist
	Events    []models.Event
	Members   []models.User
}

type ToDoListsPageData struct {
	CSRFToken       string
	User            models.User
	Band            models.Band
	PrimaryUserList models.ToDoList
	PrimaryBandList models.ToDoList
	Items           []models.ToDoList
	ListCount       int
	Notifications   []models.Notification
}

type ToDoListCreatePageData struct {
	CSRFToken     string
	User          models.User
	Band          models.Band
	ToDoList      models.ToDoList
	AssigneeIDs   map[string]bool
	Songs         []models.Song
	Setlists      []models.Setlist
	Events        []models.Event
	Members       []models.User
	Notifications []models.Notification
}

type ToDoListInfoPageData struct {
	User             models.User
	Band             models.Band
	ToDoList         models.ToDoList
	AssigneeLabel    string
	Songs            []models.Song
	Setlists         []models.Setlist
	Events           []models.Event
	BackURL          string
	RelatedReturnURL string
	Notifications    []models.Notification
}

type todoListOptions struct {
	songs    []models.Song
	setlists []models.Setlist
	events   []models.Event
	members  []models.User
}
