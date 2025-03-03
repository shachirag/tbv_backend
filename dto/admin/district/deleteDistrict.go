package district

import "go.mongodb.org/mongo-driver/bson/primitive"

type DeleteDistrictResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type EditDistrictReqDto struct {
	Name                string               `json:"name"`
	DistrictId          primitive.ObjectID   `json:"districtId"`
	OldStoreIds         []primitive.ObjectID `json:"oldStoreIds"`
	NewStoreIds         []primitive.ObjectID `json:"newStoreIds"`
	OldDistrictManagers []primitive.ObjectID `json:"oldDistrictManagers"`
	NewDistrictManagers []primitive.ObjectID `json:"newDistrictManagers"`
}

type EditDistrictResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
