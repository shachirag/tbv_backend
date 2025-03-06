package customerAuth

type UpdateCustomerReqDto struct {
	FirstName   string   `json:"firstName" bson:"firstName"`
	LastName    string   `json:"lastName" bson:"lastName"`
	PinNumber   *string  `json:"pinNumber,omitempty" bson:"pinNumber,omitempty"`
	Domain      *string  `json:"domain,omitempty" bson:"domain,omitempty"`
	Number      string   `json:"number" bson:"number"`
	Position    *string  `json:"position" bson:"position"`
	Address     *Address `json:"address" bson:"address"`
	Landline    *string  `json:"landline" bson:"landline"`
	OldImageUrl string   `json:"oldImageUrl" bson:"oldImageUrl"`
}

type UpdateCustomerResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
