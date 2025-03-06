package incident

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddIncidentReqDto struct {
	Brand            string              `json:"brand" bson:"brand"`
	Number           string              `json:"number" bson:"number"`
	Type             string              `json:"type" bson:"type"`
	Esn              string              `json:"esn" bson:"esn"`
	Sim              string              `json:"sim" bson:"sim"`
	StoreId          *primitive.ObjectID `json:"storeId" bson:"storeId"`
	LongDescription  string              `json:"longDescription" bson:"longDescription"`
	ShortDescription string              `json:"shortDescription" bson:"shortDescription"`
}

type AddIncidentResDto struct {
	Status     bool               `json:"status" bson:"status"`
	Message    string             `json:"message" bson:"message"`
	IncidentId primitive.ObjectID `json:"incidentId" bson:"incidentId"`
}

type DeleteIncidentResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}
