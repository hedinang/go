package model

type Conversation struct {
	ConversationID        string   `bson:"conversation_id" json:"conversationId"`
	FirstSenderID         string   `bson:"first_sender_id,omitempty" json:"firstSenderId,omitempty"`
	LastMessage           string   `bson:"last_message" json:"lastMessage"`
	LastMessageID         string   `bson:"last_message_id,omitempty" json:"lastMessageId,omitempty"`
	LastMessageTS         string   `bson:"last_message_ts" json:"lastMessageTs"`
	LastSenderID          string   `bson:"last_sender_id,omitempty" json:"lastSenderId,omitempty"`
	LastMessageType       string   `bson:"last_message_type,omitempty" json:"lastMessageType,omitempty"`
	Type                  string   `bson:"type" json:"type"`
	TypePriority          int      `bson:"type_priority" json:"typePriority"`
	Avatar                string   `bson:"avatar,omitempty" json:"avatar,omitempty"`
	CreatorID             string   `bson:"creatorId" json:"creatorId"`
	CreatorName           string   `bson:"creatorName" json:"creatorName"`
	ConversationName      string   `bson:"conversation_name" json:"conversationName"`
	UserIDsJoined         []string `bson:"user_ids_joined" json:"userIdsJoined"`
	IsForwardMail         *bool    `bson:"is_forward_mail,omitempty" json:"isForwardMail,omitempty"`
	ForwardConversationID string   `bson:"forward_conversation_id,omitempty" json:"forwardConversationId,omitempty"`
	Version               int      `bson:"version" json:"version"`
	Status                string   `bson:"status" json:"status"`
	CreatedAt             string   `bson:"created_at" json:"createdAt"`
	UpdatedAt             string   `bson:"updated_at" json:"updatedAt"`
	Sequence              int64    `bson:"sequence" json:"sequence"`
}
