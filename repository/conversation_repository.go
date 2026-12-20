package repository

import (
	"context"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"x/model"
)

type ConversationRepository struct{ db *mongo.Database }

func NewConversationRepository(db *mongo.Database) *ConversationRepository {
	return &ConversationRepository{db: db}
}

func (r *ConversationRepository) Create(ctx context.Context, c *model.Conversation) error {
	var counter struct {
		Seq int64 `bson:"seq"`
	}
	err := r.db.Collection("database_sequence").FindOneAndUpdate(ctx,
		bson.M{"_id": "conversation"}, bson.M{"$inc": bson.M{"seq": int64(1)}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&counter)
	if err != nil {
		return err
	}
	c.Sequence = counter.Seq
	_, err = r.db.Collection("conversation").InsertOne(ctx, c)
	return err
}

func (r *ConversationRepository) GetByID(ctx context.Context, id string) (*model.Conversation, error) {
	var c model.Conversation
	err := r.db.Collection("conversation").FindOne(ctx, bson.M{"conversation_id": id, "status": "ACTIVE"}).Decode(&c)
	if err != nil {
		return nil, err
	}
	return &c, nil
}
