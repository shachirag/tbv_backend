package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type IncidentEntity struct {
	Id               primitive.ObjectID `json:"id" bson:"_id"`
	UserId           primitive.ObjectID `json:"userId" bson:"userId"`
	IncidentId       string             `json:"incidentId" bson:"incidentId"`
	Brand            string             `json:"brand" bson:"brand"`
	Number           string             `json:"number" bson:"number"`
	Type             string             `json:"type" bson:"type"`
	IsDeleted        bool               `json:"isDeleted" bson:"isDeleted"`
	Esn              string             `json:"esn" bson:"esn"`
	StoreId          primitive.ObjectID `json:"storeId" bson:"storeId"`
	Sim              string             `json:"sim" bson:"sim"`
	LongDescription  string             `json:"longDescription" bson:"longDescription"`
	ShortDescription string             `json:"shortDescription" bson:"shortDescription"`
	PasteScreenshots []string           `json:"pasteScreenshots" bson:"pasteScreenshots"`
	UploadMedia      []string           `json:"uploadMedia" bson:"uploadMedia"`
	CreatedAt        time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time          `json:"updatedAt" bson:"updatedAt"`
}
