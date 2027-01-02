package chats

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChatsHandlerMissingAuthContext(t *testing.T) {
	handler := Handler{}
	tests := []struct {
		method     string
		path       string
		handle     http.HandlerFunc
		wantStatus int
	}{
		{http.MethodGet, "/chats", handler.ChatsPage, http.StatusInternalServerError},
		{http.MethodGet, "/chats/add", handler.CreatePage, http.StatusInternalServerError},
		{http.MethodPost, "/chats/members/select", handler.MemberSelect, http.StatusInternalServerError},
		{http.MethodPost, "/chats/members/remove", handler.MemberRemove, http.StatusInternalServerError},
		{http.MethodPost, "/chats/create", handler.Create, http.StatusInternalServerError},
		{http.MethodGet, "/chat", handler.Page, http.StatusInternalServerError},
		{http.MethodGet, "/chat/settings", handler.Settings, http.StatusInternalServerError},
		{http.MethodGet, "/chat/settings/members", handler.MemberSettings, http.StatusInternalServerError},
		{http.MethodGet, "/chat/settings/pinned-chats", handler.PinnedMessages, http.StatusInternalServerError},
		{http.MethodPost, "/chat/leave", handler.Leave, http.StatusInternalServerError},
		{http.MethodPost, "/chat/delete", handler.Delete, http.StatusInternalServerError},
		{http.MethodGet, "/chat/image", handler.ImageAddPage, http.StatusInternalServerError},
		{http.MethodPost, "/chat/image/save", handler.ImageSave, http.StatusInternalServerError},
		{http.MethodPost, "/chat/temp-art/add", handler.TempArtUpload, http.StatusInternalServerError},
		{http.MethodDelete, "/chat/temp-art/delete", handler.TempArtReset, http.StatusInternalServerError},
		{http.MethodPost, "/chat/message/reaction", handler.MessageReaction, http.StatusInternalServerError},
		// MessageEdit and MessageDelete are stubs and return an empty response.
		{http.MethodGet, "/chat/message/edit", handler.MessageEdit, http.StatusOK},
		{http.MethodPost, "/chat/message/pin", handler.MessagePin, http.StatusInternalServerError},
		{http.MethodPost, "/chat/message/pin/remove", handler.MessageUnpin, http.StatusInternalServerError},
		{http.MethodPost, "/chat/message/delete", handler.MessageDelete, http.StatusOK},
	}

	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			recorder := httptest.NewRecorder()

			test.handle(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Errorf("status code = %d; want %d", recorder.Code, test.wantStatus)
			}
			if test.wantStatus == http.StatusOK && recorder.Body.Len() != 0 {
				t.Errorf("body = %q; want an empty response", recorder.Body.String())
			}
		})
	}
}
