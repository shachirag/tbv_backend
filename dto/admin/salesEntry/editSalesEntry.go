package salesentry

type EditSalesEntryReqDto struct {
	Type     string              `json:"type" form:"type"`
	Plan     *EditPlanReqDto     `json:"plan,omitempty" bson:"plan,omitempty"`
	ModelSku *EditModelSkuReqDto `json:"modelSku,omitempty" bson:"modelSku,omitempty"`
	Career   *EditCareerReqDto   `json:"carrier,omitempty" bson:"carrier,omitempty"`
	Port     *EditPortReqDto     `json:"port,omitempty" bson:"port,omitempty"`
}

type EditPlanReqDto struct {
	Name      string  `json:"name" bson:"name"`
	Code      string  `json:"code" bson:"code"`
	Value     float64 `json:"value" bson:"value"`
	Type      string  `json:"type" bson:"type"`
	StartDate string  `json:"startDate" bson:"startDate"`
	EndDate   string  `json:"endDate" bson:"endDate"`
}

type EditCareerReqDto struct {
	PlanDropDown string `json:"planDropDown" bson:"planDropDown"`
}

type EditPortReqDto struct {
	Name      string `json:"name" bson:"name"`
	Type      string `json:"type" bson:"type"`
	StartDate string `json:"startDate" bson:"startDate"`
	EndDate   string `json:"endDate" bson:"endDate"`
}

type EditModelSkuReqDto struct {
	CommonName string  `json:"commonName" bson:"commonName"`
	Name       string  `json:"name" bson:"name"`
	Sku        string  `json:"sku" bson:"sku"`
	Upc        string  `json:"upc" bson:"upc"`
	ProductId  string  `json:"productId" bson:"productId"`
	SrpCost    float64 `json:"srpCost" bson:"srpCost"`
	Kitt       string  `json:"kitt" bson:"kitt"`
	Type       string  `json:"type" bson:"type"`
	StartDate  string  `json:"startDate" bson:"startDate"`
	EndDate    string  `json:"endDate" bson:"endDate"`
}

type EditSalesEntryResDto struct {
	Status  bool     `json:"status"`
	Message string   `json:"message"`
	Errors  []string `json:"errors"`
}
