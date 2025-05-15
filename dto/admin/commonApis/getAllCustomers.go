package commonApis

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetCustomersPaginationRes struct {
	Status  bool                        `json:"status"`
	Message string                      `json:"message"`
	Data    CustomersPaginationResponse `json:"data"`
}

type CustomersPaginationResponse struct {
	Total        int               `json:"total"`
	PerPage      int               `json:"perPage"`
	CurrentPage  int               `json:"currentPage"`
	TotalPages   int               `json:"totalPages"`
	CustomersRes []GetCustomersRes `json:"customers"`
}

type GetCustomersRes struct {
	Id           primitive.ObjectID `json:"id" bson:"id"`
	FirstName    string             `json:"firstName" bson:"firstName"`
	LastName     string             `json:"lastName" bson:"lastName"`
	Email        string             `json:"email" bson:"email"`
	DisplayDate  time.Time          `json:"displayDate" bson:"displayDate"`
	MobileNumber string             `json:"mobileNumber" bson:"mobileNumber"`
}
