package commonApis

import "go.mongodb.org/mongo-driver/bson/primitive"

type EditCustomerResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type EditCustomerReqDto struct {
	CustomerId primitive.ObjectID `json:"customerId"`
	FirstName  string             `json:"firstName"`
	LastName   string             `json:"lastName"`
	Address    string             `json:"address"`
}
