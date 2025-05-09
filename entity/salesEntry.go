package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SalesEntryEntity struct {
	Id           primitive.ObjectID `json:"id" bson:"_id"`
	Type         string             `json:"type" bson:"type"`
	SerialNumber *int32             `json:"serialNumber,omitempty" bson:"serialNumber,omitempty"`
	Plan         *PlanEntity        `json:"plan,omitempty" bson:"plan,omitempty"`
	ModelSku     *ModelSkuEntity    `json:"modelSku,omitempty" bson:"modelSku,omitempty"`
	Career       *CareerEntity      `json:"carrier,omitempty" bson:"carrier,omitempty"`
	Port         *PortEntity        `json:"port,omitempty" bson:"port,omitempty"`
	IsDeleted    bool               `json:"isDeleted" bson:"isDeleted"`
	CreatedAt    time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt    time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type PlanEntity struct {
	Name      string    `json:"name" bson:"name"`
	Code      string    `json:"code" bson:"code"`
	Value     float64   `json:"value" bson:"value"`
	Type      string    `json:"type" bson:"type"`
	StartDate time.Time `json:"startDate" bson:"startDate"`
	EndDate   time.Time `json:"endDate" bson:"endDate"`
}

type CareerEntity struct {
	PlanDropDown string `json:"planDropDown" bson:"planDropDown"`
}

type PortEntity struct {
	Name      string    `json:"name" bson:"name"`
	Type      string    `json:"type" bson:"type"`
	StartDate time.Time `json:"startDate" bson:"startDate"`
	EndDate   time.Time `json:"endDate" bson:"endDate"`
}

type ModelSkuEntity struct {
	CommonName string    `json:"commonName" bson:"commonName"`
	Name       string    `json:"name" bson:"name"`
	Sku        string    `json:"sku" bson:"sku"`
	Upc        string    `json:"upc" bson:"upc"`
	ProductId  string    `json:"productId" bson:"productId"`
	Kitt       string    `json:"kitt" bson:"kitt"`
	Type       string    `json:"type" bson:"type"`
	SrpCost    float64   `json:"srpCost" bson:"srpCost"`
	StartDate  time.Time `json:"startDate" bson:"startDate"`
	EndDate    time.Time `json:"endDate" bson:"endDate"`
}
