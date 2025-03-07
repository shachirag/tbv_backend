package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type InboxEntity struct {
	Id            primitive.ObjectID    `json:"id" bson:"_id"`
	UserId        primitive.ObjectID    `json:"userId" bson:"userId"`
	FirstName     string                `json:"firstName" bson:"firstName"`
	LastName      string                `json:"lastName" bson:"lastName"`
	Status        string                `json:"status" bson:"status"`
	Stores        *[]primitive.ObjectID `json:"stores,omitempty" bson:"stores,omitempty"`
	DisplayedOnly []string              `json:"displayedOnly" bson:"displayedOnly"`
	MasterAgentId *primitive.ObjectID   `json:"masterAgentId,omitempty" bson:"masterAgentId,omitempty"`
	Role          string                `json:"role" bson:"role"`
	CreatedAt     time.Time             `json:"createdAt" bson:"createdAt"`
	UpdatedAt     time.Time             `json:"updatedAt" bson:"updatedAt"`
}
