package district

import "go.mongodb.org/mongo-driver/bson/primitive"

type DeleteDistrictResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type EditDistrictReqDto struct {
	Name             string               `json:"name"`
	DistrictId       primitive.ObjectID   `json:"districtId"`
	AddStoreIds      []primitive.ObjectID `json:"addStoreIds"`
	RemoveStoreIds   []primitive.ObjectID `json:"removeStoreIds"`
	DistrictManagers []primitive.ObjectID `json:"districtManagers"`
	DeleteManagers   []primitive.ObjectID `json:"deleteManagers"`
}

type EditDistrictResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
