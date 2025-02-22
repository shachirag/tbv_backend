package district

import "go.mongodb.org/mongo-driver/bson/primitive"

type DistrictManagersRes struct {
	Id   primitive.ObjectID `json:"id" bson:"id"`
	Name string             `json:"name" bson:"name"`
}

type GetDistrictManagersRes struct {
	Status              bool                  `json:"status"`
	Message             string                `json:"message"`
	DistrictManagersRes []DistrictManagersRes `json:"data"`
}
