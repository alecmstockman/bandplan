package models

import (
	"time"
)

type MessageReaction struct {
	ID         string    `json:"_"`
	ReactionID string    `json:"reaction_id"`
	MessageID  string    `json:"-"`
	UserName   string    `json:"-"`
	UserID     string    `json:"user_id"`
	Reaction   string    `json:"reaction"`
	CreatedAt  time.Time `json:"created_at"`
}

type Message struct {
	ID               int
	MessageID        string
	BandID           string
	UserID           string
	ProfileImagePath string
	UserName         string
	ChatID           string
	ChatName         string
	Body             string
	ReplyToMessageID *string
	ReplyToUserName  string
	ReplyToBody      string
	IsPinned         bool
	PinnedAt         *time.Time
	PinnedBy         *string
	Reactions        []MessageReaction
	CreatedAt        time.Time
	EditedAt         *time.Time
	IsUnread         bool
}

type ChatPreview struct {
	ChatID            string
	UserID            string
	Name              string
	IsPrimary         string
	ImageID           string
	ImagePath         string
	LatestMessageID   string
	LatestSenderID    string
	LatestSenderName  string
	LatestMessage     string
	LatestMessageTime time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type PinnedChatsPageData struct {
	User          User
	Band          Band
	ChatID        string
	Messages      []Message
	Notifications []Notification
}

type ChatsPageData struct {
	CSRFToken     string
	User          User
	Band          Band
	Members       []User
	PrimaryChat   ChatPreview
	Chats         []ChatPreview
	Notifications []Notification
}

type ChatPageData struct {
	BackURL       string
	User          User
	Band          Band
	Members       []User
	Chat          Chat
	Messages      []Message
	Notifications []Notification
}

type ChatSettingsPageData struct {
	User          User
	Band          Band
	Members       []User
	Chat          Chat
	Messages      []Message
	NonMembers    []User
	Notifications []Notification
}

type Chat struct {
	ID                int
	ChatID            string
	BandID            string
	UserID            string
	Name              string
	Slug              string
	IsPrimary         bool
	ImageID           string
	ImagePath         string
	LatestMessage     string
	LatestMessageTime time.Time
	CreatedAt         time.Time
	CreatedBy         string
	UpdatedAt         time.Time
	UpdatedBy         string
	LastMessage       time.Time
}
