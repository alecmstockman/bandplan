package chats

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChatsHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method string
		path   string
		handle http.HandlerFunc
	}{
		{http.MethodGet, "/chats", handler.ChatsPage},
		{http.MethodGet, "/chats/add", handler.CreatePage},
		{http.MethodPost, "/chats/members/select", handler.MemberSelect},
		{http.MethodPost, "/chats/members/remove", handler.MemberRemove},
		{http.MethodPost, "/chats/create", handler.Create},
		{http.MethodGet, "/chat", handler.Page},
		{http.MethodGet, "/chat/settings", handler.Settings},
		{http.MethodGet, "/chat/settings/members", handler.MemberSettings},
		{http.MethodGet, "/chat/settings/pinned-chats", handler.PinnedMessages},
		{http.MethodPost, "/chat/leave", handler.Leave},
		{http.MethodPost, "/chat/delete", handler.Delete},
		{http.MethodGet, "/chat/image", handler.ImageAddPage},
		{http.MethodPost, "/chat/image/save", handler.ImageSave},
		{http.MethodPost, "/chat/temp-art/add", handler.TempArtUpload},
		{http.MethodDelete, "/chat/temp-art/delete", handler.TempArtReset},
		{http.MethodPost, "/chat/message/reaction", handler.MessageReaction},
		{http.MethodPost, "/chat/message/pin", handler.MessagePin},
		{http.MethodPost, "/chat/message/pin/remove", handler.MessageUnpin},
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
