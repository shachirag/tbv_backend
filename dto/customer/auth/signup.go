package customerAuth

import "go.mongodb.org/mongo-driver/bson/primitive"

type (
	CustomerReqDto struct {
		Email       string `json:"email" bson:"email"`
		PhoneNumber string `json:"phoneNumber" bson:"phoneNumber"`
		Role        string `json:"role" bson:"role"`
	}
	SignupResponseDto struct {
		Status  bool   `json:"status"`
		Message string `json:"message"`
	}
)

type SignupVerifyOtpReqDto struct {
	FirstName       string       `json:"firstName" bson:"firstName"`
	LastName        string       `json:"lastName" bson:"lastName"`
	TokenId         string       `json:"tokenId" bson:"tokenId"`
	Email           string       `json:"email" bson:"email"`
	LandLine        *string      `json:"landline" bson:"landline"`
	MobileNumber    MobileNumber `json:"mobileNumber" bson:"mobileNumber"`
	PinNumber       *string      `json:"pinNumber" bson:"pinNumber"`
	MainTspId       string       `json:"mainTspId" bon:"mainTspId"`
	BusinessAddress *Address     `json:"businessAddress,omitempty" bson:"businessAddress,omitempty"`
	Password        string       `json:"password" bson:"password"`
	EnteredOTP      string       `json:"otp" bson:"otp"`
	Role            string       `json:"role" bson:"role"`
}

type SignupVerifyOtpOuterReqDto struct {
	FirstName       string       `json:"firstName" bson:"firstName"`
	LastName        string       `json:"lastName" bson:"lastName"`
	Domain          string       `json:"domain" bson:"domain"`
	Position        string       `json:"position" bson:"position"`
	Email           string       `json:"email" bson:"email"`
	LandLine        *string      `json:"landline" bson:"landline"`
	MobileNumber    MobileNumber `json:"mobileNumber" bson:"mobileNumber"`
	PinNumber       *string      `json:"pinNumber" bson:"pinNumber"`
	BusinessAddress *Address     `json:"businessAddress,omitempty" bson:"businessAddress,omitempty"`
	Password        string       `json:"password" bson:"password"`
	MainTspId       string       `json:"mainTspId" bson:"mainTspId"`
	EnteredOTP      string       `json:"otp" bson:"otp"`
	Role            string       `json:"role" bson:"role"`
}

type Address struct {
	MainOfficeAddress string `json:"mainOfficeAddress" bson:"mainOfficeAddress"`
	ShortState        string `json:"shortState" bson:"shortState"`
	Address           string `json:"address" bson:"address"`
	City              string `json:"city" bson:"city"`
	State             string `json:"state" bson:"state"`
	ZipCode           string `json:"zipCode" bson:"zipCode"`
}

type AddStoreReqDto struct {
	StoreName string `json:"storeName" bson:"storeName"`
}

type ChangeApprovalRequestReqDto struct {
	IsMasterAgentAutoApproval bool               `json:"isMasterAgentAutoApproval"`
	MasterAgentId             primitive.ObjectID `json:"masterAgentId"`
}

type ChangeApprovalRequestResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type SignupVerifyOtpResDto struct {
	Status   bool           `json:"status"`
	Message  string         `json:"message"`
	Token    string         `json:"token"`
	Customer CustomerResDto `json:"data"`
}

type AddStoreResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    Data   `json:"data"`
}

type Data struct {
	Id        string `json:"id"`
	StoreName string `json:"storeName"`
}
