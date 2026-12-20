package service

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"strings"
	"time"
	"x/model"
)

type ConversationStore interface {
	Create(context.Context, *model.Conversation) error
	GetByID(context.Context, string) (*model.Conversation, error)
}
type ConversationService struct{ store ConversationStore }

func NewConversationService(store ConversationStore) *ConversationService {
	return &ConversationService{store: store}
}

type CreateConversation struct {
	Type             string   `json:"type"`
	ConversationName string   `json:"conversationName"`
	CreatorID        string   `json:"creatorId"`
	CreatorName      string   `json:"creatorName"`
	UserIDsJoined    []string `json:"userIdsJoined"`
}

var ErrInvalidConversation = errors.New("provide creatorId and either a named GROUP or a PERSONAL conversation with two distinct members")

func (s *ConversationService) Create(ctx context.Context, in CreateConversation) (*model.Conversation, error) {
	creator := strings.TrimSpace(in.CreatorID)
	name := strings.TrimSpace(in.ConversationName)
	members := []string{creator}
	seen := map[string]bool{creator: true}
	for _, id := range in.UserIDsJoined {
		id = strings.TrimSpace(id)
		if id != "" && !seen[id] {
			members = append(members, id)
			seen[id] = true
		}
	}
	if creator == "" || !(in.Type == "GROUP" && name != "" || in.Type == "PERSONAL" && len(members) == 2) {
		return nil, ErrInvalidConversation
	}
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	c := &model.Conversation{
		ConversationID: uuid.NewString(), Type: in.Type, ConversationName: name,
		CreatorID: creator, CreatorName: in.CreatorName, UserIDsJoined: members,
		Status: "ACTIVE", CreatedAt: now, UpdatedAt: now, LastMessageTS: now,
	}
	if err := s.store.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *ConversationService) GetByID(ctx context.Context, id string) (*model.Conversation, error) {
	return s.store.GetByID(ctx, id)
}
