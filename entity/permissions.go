package entity

type PermissionMiscEntity struct {
	Id                                      string           `json:"id" bson:"_id"`
	Permissions                             []AllPermission  `json:"allPermissions" bson:"allPermissions"`
	DealerDefaultPermissions                *[]AllPermission `json:"dealerDefaultPermissions" bson:"dealerDefaultPermissions"`
	MasterAgentDefaultPermissions           *[]AllPermission `json:"masterAgentDefaultPermissions" bson:"masterAgentDefaultPermissions"`
	DistrictManagerDefaultPermissions       *[]AllPermission `json:"districtManagerDefaultPermissions" bson:"districtManagerDefaultPermissions"`
	StoreManagerDefaultPermissions          *[]AllPermission `json:"storeManagerDefaultPermissions" bson:"storeManagerDefaultPermissions"`
	StoreAssociateManagerDefaultPermissions *[]AllPermission `json:"storeAssistantManagerDefaultPermissions" bson:"storeAssistantManagerDefaultPermissions"`
	StoreAssociateDefaultPermissions        *[]AllPermission `json:"storeAssociateDefaultPermissions" bson:"storeAssociateDefaultPermissions"`
	OperationsDefaultPermissions            *[]AllPermission `json:"operationsDefaultPermissions" bson:"operationsDefaultPermissions"`
}

type AllPermission struct {
	ToolName    string                  `json:"toolName" bson:"toolName"`
	Tool        string                  `json:"tool" bson:"tool"`
	Permissions []PermissionsEntityPart `json:"permissions" bson:"permissions"`
}

type PermissionsEntityPart struct {
	Title          string           `json:"title" bson:"title"`
	Tag            string           `json:"tag" bson:"tag"`
	SubPermissions *[]SubPermissions `json:"subPermissions,omitempty" bson:"subPermissions,omitempty"`
}

type SubPermissions struct {
	Title string `json:"title" bson:"title"`
	Tag   string `json:"tag" bson:"tag"`
}

type PermissionsMisc struct {
	Id                                      string          `json:"id" bson:"_id"`
	Permissions                             AllPermissions  `json:"permissions" bson:"permissions"`
	DealerDefaultPermissions                *AllPermissions `json:"dealerDefaultPermissions" bson:"dealerDefaultPermissions"`
	MasterAgentDefaultPermissions           *AllPermissions `json:"masterAgentDefaultPermissions" bson:"masterAgentDefaultPermissions"`
	DistrictManagerDefaultPermissions       *AllPermissions `json:"districtManagerDefaultPermissions" bson:"districtManagerDefaultPermissions"`
	StoreManagerDefaultPermissions          *AllPermissions `json:"storeManagerDefaultPermissions" bson:"storeManagerDefaultPermissions"`
	StoreAssociateManagerDefaultPermissions *AllPermissions `json:"storeAssociateManagerDefaultPermissions" bson:"storeAssociateManagerDefaultPermissions"`
	StoreAssociateDefaultPermissions        *AllPermissions `json:"storeAssociateDefaultPermissions" bson:"storeAssociateDefaultPermissions"`
	OperationsDefaultPermissions            *AllPermissions `json:"operationsDefaultPermissions" bson:"operationsDefaultPermissions"`
}

type AllPermissions struct {
	IncidentReports []string         `json:"incidentReports" bson:"incidentReports"`
	Sales           []string         `json:"sales" bson:"sales"`
	Calculator      []CalculatorData `json:"calculator" bson:"calculator"`
}

type CalculatorData struct {
	Calculator string        `json:"calculatorPerm" bson:"calculatorPerm"`
	Sheets     *[]SheetsData `json:"sheets" bson:"sheets"`
}

// type DefaultPermissions struct {
// 	IncidentReports []string `json:"incidentReports" bson:"incidentReports"`
// 	Sales           []string `json:"sales" bson:"sales"`
// 	Calculator      string   `json:"calculator" bson:"calculator"`
// }
