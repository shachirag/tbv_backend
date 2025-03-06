package masterAgent

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddMasterAgentRepReqDto struct {
	RepName                   string             `json:"repName" bson:"repName"`
	RepMobile                 string             `json:"repMobile" bson:"repMobile"`
	RepPosition               string             `json:"repPosition" bson:"repPosition"`
	Email                     string             `json:"email" bson:"email"`
	IsMasterAgentAutoApproval bool               `json:"isMasterAgentAutoApproval" bson:"isMasterAgentAutoApproval"`
	MasterAgentId             primitive.ObjectID `json:"masterAgentId" bson:"masterAgentId"`
}

type SendLoginCreds struct {
	Email string `json:"email" bson:"email"`
}

type DeleteMasterAgentRepReqDto struct {
	// RepId                       primitive.ObjectID `json:"repId" bson:"repId"`
	MasterAgentRepresentativeId primitive.ObjectID `json:"masterAgentRepresentativeId" bson:"masterAgentRepresentativeId"`
}

type AddMasterAgentRepResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
