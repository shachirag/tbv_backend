package commonApis

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CustomerDetailRes struct {
	Id            primitive.ObjectID `json:"id" bson:"id"`
	FirstName     string             `json:"firstName" bson:"firstName"`
	LastName      string             `json:"lastName" bson:"lastName"`
	Email         string             `json:"email" bson:"email"`
	Address       string             `json:"address" bson:"address"`
	MobileNumbers []string           `json:"mobileNumbers" bson:"mobileNumbers"`
	Stores        []Stores           `json:"stores" bson:"stores"`
	DisplayDate   time.Time          `json:"displayDate" bson:"displayDate"`
}

type GetCustomerDetailRes struct {
	Status  bool              `json:"status"`
	Message string            `json:"message"`
	DataRes CustomerDetailRes `json:"data"`
}
