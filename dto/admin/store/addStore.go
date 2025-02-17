package store

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddStoreReqDto struct {
	TspId           int64               `json:"tspId" bson:"tspId"`
	DealerId        *primitive.ObjectID `json:"dealerId" bson:"dealerId"`
	ContactNumber   string              `json:"contactNumber" bson:"contactNumber"`
	BusinessAddress Address             `json:"businessAddress" bson:"businessAddress"`
	BusinessName    string              `json:"businessName" bson:"businessName"`
	Email           string              `json:"email" bson:"email"`
	MasterAgentId   *primitive.ObjectID `json:"masterAgentId" bson:"masterAgentId"`
	NewMasterAgent  *NewMasterAgent     `json:"newMasterAgent" bson:"newMasterAgent"`
	NewDealer       *NewDealer          `json:"newDealer" bson:"newDealer"`
	WhatsApp        string              `json:"whatsApp" bson:"whatsApp"`
	DbaName         string              `json:"dbaName" bson:"dbaName"`
}

type NewMasterAgent struct {
	FirstName     string  `json:"firstName" bson:"firstName"`
	LastName      string  `json:"lastName" bson:"lastName"`
	Email         string  `json:"email" bson:"email"`
	ContactNumber *string `json:"contactNumber" bson:"contactNumber"`
}

type NewDealer struct {
	FirstName     string  `json:"firstName" bson:"firstName"`
	LastName      string  `json:"lastName" bson:"lastName"`
	Email         string  `json:"email" bson:"email"`
	ContactNumber *string `json:"contactNumber" bson:"contactNumber"`
}

type MasterAgentRep struct {
	RepName     string `json:"repName" bson:"repName"`
	RepMobile   string `json:"repMobile" bson:"repMobile"`
	RepPosition string `json:"repPosition" bson:"repPositions"`
}

type AddStoreResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
