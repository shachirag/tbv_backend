package dealer

type GetPermissionsResDto struct {
	Status  bool                `json:"status"`
	Message string              `json:"message"`
	Data    PermissionsResponse `json:"data"`
}

type PermissionsResponse struct {
	AllPermissions     []AllPermission `json:"allPermissions"`
	DefaultPermissions []AllPermission `json:"defaultPermissions"`
}

type AllPermission struct {
	ToolName    string                  `json:"toolName" bson:"toolName"`
	Tool        string                  `json:"tool" bson:"tool"`
	Permissions []PermissionsEntityPart `json:"permissions" bson:"permissions"`
}

type PermissionsEntityPart struct {
	Title          string            `json:"title" bson:"title"`
	Tag            string            `json:"tag" bson:"tag"`
	SubPermissions *[]SubPermissions `json:"subPermissions,omitempty" bson:"subPermissions,omitempty"`
}

type SubPermissions struct {
	Title string `json:"title" bson:"title"`
	Tag   string `json:"tag" bson:"tag"`
}

type AllPermissions struct {
	Calculator     []CalculatorData `json:"calculator" bson:"calculator"`
	IncidentReport []string         `json:"incidentReport" bson:"incidentReport"`
	Sales          []string         `json:"sales" bson:"sales"`
}

type CalculatorData struct {
	Calculator string        `json:"calculator" bson:"calculator"`
	Sheets     *[]SheetsData `json:"sheets" bson:"sheets"`
}
