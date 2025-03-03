package incident

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetIncidentsPaginationRes struct {
	Status  bool                        `json:"status"`
	Message string                      `json:"message"`
	Data    IncidentsPaginationResponse `json:"data"`
}

type IncidentsPaginationResponse struct {
	Total        int               `json:"total"`
	PerPage      int               `json:"perPage"`
	CurrentPage  int               `json:"currentPage"`
	TotalPages   int               `json:"totalPages"`
	IsExport     bool              `json:"isExport"`
	IncidentsRes []GetIncidentsRes `json:"incidents"`
}

type GetIncidentsRes struct {
	Id                primitive.ObjectID `json:"id" bson:"id"`
	Inc               string             `json:"inc" bson:"inc"`
	Date              string             `json:"date" bson:"date"`
	Type              string             `json:"type" bson:"Type"`
	ShortDesc         string             `json:"shortDesc" bson:"shortDesc"`
	LongDesc          string             `json:"longDesc" bson:"longDesc"`
	Sim               string             `json:"sim" bson:"sim"`
	Esn               string             `json:"esn" bson:"esn"`
	PositionShortName string             `json:"positionShortName,omitempty" bson:"positionShortName,omitempty"`
	SubmittedBy       string             `json:"submittedBy" bson:"submittedBy"`
	Store             Store              `json:"store" bson:"store"`
	UserId            string             `json:"userId" bson:"userId"`
	ZipCode           *string            `json:"zipCode,omitempty" bson:"zipCode,omitempty"`
	RepName           *string            `json:"repName,omitempty" bson:"repName,omitempty"`
	Brand             string             `json:"brand" bson:"brand"`
	Phone             string             `json:"phone" bson:"phone"`
	UploadMedia       []string           `json:"uploadMedia" bson:"uploadMedia"`
	PasteScreenshots  []string           `json:"pasteScreenshots" bson:"pasteScreenshots"`
	IsAdd             bool               `json:"isAdd" bson:"isAdd"`
	IsExport          bool               `json:"isExport" bson:"isExport"`
	IsView            bool               `json:"isView" bson:"isView"`
	IsDelete          bool               `json:"isDelete" bson:"isDelete"`
	IsEdit            bool               `json:"isEdit" bson:"isEdit"`
}

type Store struct {
	Id        primitive.ObjectID `json:"id" bson:"id"`
	StoreName string             `json:"storeName" bson:"storeName"`
}
