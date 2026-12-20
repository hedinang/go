package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"x/model"
	"x/service"
)

type testStore struct{ saved *model.Conversation }

func (s *testStore) Create(_ context.Context, c *model.Conversation) error { s.saved = c; return nil }
func (s *testStore) GetByID(_ context.Context, id string) (*model.Conversation, error) {
	if s.saved == nil || s.saved.ConversationID != id {
		return nil, mongo.ErrNoDocuments
	}
	return s.saved, nil
}

func TestConversation(t *testing.T) {
	mux := http.NewServeMux()
	RegisterConversations(mux, service.NewConversationService(&testStore{}))
	request := func(method, path, body string, status int) string {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s: got %d %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	request("GET", "/conversations/missing", "", 404)
	request("POST", "/conversations", `{"type":"PERSONAL","creatorId":"a"}`, 400)
	body := request("POST", "/conversations", `{"type":"GROUP","creatorId":"a","conversationName":"Demo","userIdsJoined":["b","b"]}`, 201)
	var c model.Conversation
	if json.Unmarshal([]byte(body), &c) != nil || c.ConversationID == "" || c.Status != "ACTIVE" || strings.Join(c.UserIDsJoined, ",") != "a,b" {
		t.Fatal(body)
	}
	if request("GET", "/conversations/"+c.ConversationID, "", 200) != body {
		t.Fatal("conversation changed")
	}
}
