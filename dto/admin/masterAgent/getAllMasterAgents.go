package masterAgent

import "go.mongodb.org/mongo-driver/bson/primitive"

type GetMasterAgentsPaginationRes struct {
	Status  bool                           `json:"status"`
	Message string                         `json:"message"`
	Data    MasterAgentsPaginationResponse `json:"data"`
}

type MasterAgentsPaginationResponse struct {
	Total           int                  `json:"total"`
	PerPage         int                  `json:"perPage"`
	CurrentPage     int                  `json:"currentPage"`
	TotalPages      int                  `json:"totalPages"`
	MasterAgentsRes []GetMasterAgentsRes `json:"masterAgentsRes"`
}

type GetMasterAgentsRes struct {
	Id                    primitive.ObjectID `json:"id" bson:"id"`
	FirstName             string             `json:"firstName" bson:"firstName"`
	LastName              string             `json:"lastName" bson:"lastName"`
	Email                 string             `json:"email" bson:"email"`
	MobileNumber          MobileNumber       `json:"mobileNumber" bson:"mobileNumber"`
	NoOfStores            int64              `json:"noOfStores" bson:"noOfStores"`
	IsRegistered          bool               `json:"isRegistered" bson:"isRegistered"`
	IsAlreadyPasswordSend bool               `json:"isAlreadyPasswordSend" bson:"isAlreadyPasswordSend"`
}

type MobileNumber struct {
	DialCode string `json:"dialCode" bson:"dialCode"`
	Number   string `json:"number" bson:"number"`
}
