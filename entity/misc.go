package entity

import "time"

type MongoDbRealmEntity struct {
	ID                     string `json:"id" bson:"_id"`
	AccessToken            string `json:"token" bson:"token"`
	RefreshToken           string `json:"refreshToken" bson:"refreshToken"`
	Service                string `json:"service" bson:"service"`
	AccessTokenExpiryTime  int64  `json:"accessTokenExpiryTime" bson:"accessTokenExpiryTime"`
	RefreshTokenExpiryTime int64  `json:"refreshTokenExpiryTime" bson:"refreshTokenExpiryTime"`
}

type BrandsEntity struct {
	ID     string   `json:"id" bson:"_id"`
	Brands []string `json:"brands" bson:"brands"`
}

type UsaStatesMiscEntity struct {
	ID     string   `json:"id" bson:"_id"`
	States []States `json:"states" bson:"states"`
}

type States struct {
	Name      string `json:"name" bson:"name"`
	ShortName string `json:"shortName" bson:"shortName"`
}

type IncidentTypesEntity struct {
	ID            string   `json:"id" bson:"_id"`
	IncidentTypes []string `json:"incidentTypes" bson:"incidentTypes"`
}

type SheetsEntity struct {
	ID     string   `json:"id" bson:"_id"`
	Sheets []Sheets `json:"sheets" bson:"sheets"`
}

type Sheets struct {
	ModifiedDateTime time.Time `json:"modifiedDateTime" bson:"modifiedDateTime"`
	Name             string    `json:"name" bson:"name"`
	SheetId          string    `json:"sheetId" bson:"sheetId"`
	SheetName        string    `json:"sheetName" bson:"sheetName"`
}

// func (z *MongoDbRealmEntity) IsExpired() bool {
// 	return time.Now().Unix() > z.AccessTokenExpiryTime
// }

type PlanTypesEntity struct {
	ID        string   `json:"id" bson:"_id"`
	PlanTypes []string `json:"planTypes" bson:"planTypes"`
}

type PortTypesEntity struct {
	ID        string   `json:"id" bson:"_id"`
	PortTypes []string `json:"portTypes" bson:"portTypes"`
}

type ModelSkuTypesEntity struct {
	ID            string   `json:"id" bson:"_id"`
	ModelSkuTypes []string `json:"modelSkuTypes" bson:"modelSkuTypes"`
}

type KittEntity struct {
	ID   string   `json:"id" bson:"_id"`
	Kitt []string `json:"kitt" bson:"kitt"`
}
