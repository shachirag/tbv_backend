package masterAgent

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddMasterAgentRepReqDto struct {
	RepName       string             `json:"repName" bson:"repName"`
	RepMobile     string             `json:"repMobile" bson:"repMobile"`
	RepPosition   string             `json:"repPosition" bson:"repPosition"`
	MasterAgentId primitive.ObjectID `json:"masterAgentId" bson:"masterAgentId"`
}

type SendLoginCreds struct {
	Email string `json:"email" bson:"email"`
}

type DeleteMasterAgentRepReqDto struct {
	RepId         primitive.ObjectID `json:"repId" bson:"repId"`
	MasterAgentId primitive.ObjectID `json:"masterAgentId" bson:"masterAgentId"`
}

type AddMasterAgentRepResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
