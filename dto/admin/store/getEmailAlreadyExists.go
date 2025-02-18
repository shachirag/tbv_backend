package store

import "go.mongodb.org/mongo-driver/bson/primitive"

type EmailAlreadyExistsRes struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	FirstName string             `json:"firstName" bson:"firstName"`
	LastName  string             `json:"lastName" bson:"lastName"`
	Email     string             `json:"email" bson:"email"`
}

type EmailAlreadyExistsReq struct {
	Email string `json:"email" bson:"email"`
	Role  string `json:"role" bson:"role"`
}

type GetEmailAlreadyExistsRes struct {
	Status                bool                  `json:"status"`
	Message               string                `json:"message"`
	IsExist               bool                  `json:"isExist"`
	EmailAlreadyExistsRes EmailAlreadyExistsRes `json:"data"`
}
