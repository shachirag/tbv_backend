package district

import "go.mongodb.org/mongo-driver/bson/primitive"

type DeleteDistrictResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type EditDistrictReqDto struct {
	Name             string               `json:"name"`
	DistrictId       primitive.ObjectID   `json:"districtId"`
	StoreIds         []primitive.ObjectID `json:"storeIds"`
	DistrictManagers []primitive.ObjectID `json:"districtManagers"`
}

type EditDistrictResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
