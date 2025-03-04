package dealer

import "go.mongodb.org/mongo-driver/bson/primitive"

type AcceptRejectInvitationReqDto struct {
	RequestId   primitive.ObjectID    `json:"requestId" bson:"requestId"`
	Role        string                `json:"role" bson:"role"`
	Status      string                `json:"status" bson:"status"`
	StoreIds    *[]primitive.ObjectID `json:"storeIds" bson:"storeIds"`
	DistrictIds *[]primitive.ObjectID `json:"districtIds" bson:"districtIds"`
	Perimssions *[]PermissionsData    `json:"permissions" bson:"permissions"`
}

type AcceptRejectInvitationResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
