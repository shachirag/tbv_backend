package store

import "go.mongodb.org/mongo-driver/bson/primitive"

type EditStoreReqDto struct {
	StoreId                 primitive.ObjectID  `json:"storeId" bson:"storeId"`
	TwsNumber               string              `json:"twsNumber" bson:"twsNumber"`
	TspId                   string               `json:"tspId" bson:"tspId"`
	MasterAgentId           *primitive.ObjectID `json:"masterAgentId" bson:"masterAgentId"`
	DealerId                *primitive.ObjectID `json:"dealerId" bson:"dealerId"`
	IsSendLoginCreds        *bool               `json:"isSendLoginCreds" bson:"isSendLoginCreds"`
	IssSendRegistrationLink *bool               `json:"isSendRegistrationLink" bson:"isSendRegistrationLink"`
	NewMasterAgent          *NewMasterAgent     `json:"newMasterAgent" bson:"newMasterAgent"`
	NewDealer               *NewDealer          `json:"newDealer" bson:"newDealer"`
	StorePhoneNumber        string              `json:"storePhoneNumber" bson:"storePhoneNumber"`
	StoreEmail              string              `json:"storeEmail" bson:"storeEmail"`
	StoreAddress            Address             `json:"businessAddress" bson:"businessAddress"`
	BusinessName            string              `json:"businessName" bson:"businessName"`
	DbaName                 string              `json:"dbaName" bson:"dbaName"`
	StoreWhatsAppNumber     string              `json:"storeWhatsAppNumber" bson:"storeWhatsAppNumber"`
}

type EditStoreResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
