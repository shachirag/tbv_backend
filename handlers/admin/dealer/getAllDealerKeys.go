package dealer

import (
	"fmt"
	"strconv"
	"tbvAssistant/database"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Response structure
type GetDealersResponse struct {
	Status  bool                `json:"status"`
	Message string              `json:"message"`
	Data    DealersDataResponse `json:"data"`
}

type DealersDataResponse struct {
	Dealers []DealersResponse `json:"response"`
}

type DealersResponse struct {
	Name  string `json:"name"`
	Count int64  `json:"count,omitempty"`
}

// @Summary Fetch Dealers
// @Description Fetch Dealers
// @Tags admin
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Param type query string false "type (e.g., storeName, plan, carrier, etc.)"
// @Param isRegistered query bool true "isRegistered"
// @Produce json
// @Success 200 {object} GetDealersResponse
// @Router /admin/dealers/get-dealer-keys [get]
func GetAllDealerWithCustomResponse(c *fiber.Ctx) error {
	typeParam := c.Query("type", "")
	isRegistered := c.Query("isRegistered", "")

	if isRegistered == "" {
		return c.Status(fiber.StatusBadRequest).JSON(GetDealersResponse{
			Status:  false,
			Message: "isRegistered is required",
		})
	}

	isRegisteredBool, err := strconv.ParseBool(isRegistered)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetDealersResponse{
			Status:  false,
			Message: "Invalid isRegistered value. Expected 'true' or 'false'.",
		})
	}

	userColl := database.GetCollection("user")

	filter := bson.M{
		"status.isDeleted":                 false,
		"status.isBlocked":                 false,
		"status.registration.isRegistered": isRegisteredBool,
		"role":                             "dealer",
	}

	findOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := userColl.Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(GetDealersResponse{
				Status:  false,
				Message: "No Dealer data found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(GetDealersResponse{
			Status:  false,
			Message: "Failed to fetch Dealer from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	// Maps to store unique values
	noOfStores := make(map[int64]struct{})
	fullName := make(map[string]struct{})
	email := make(map[string]struct{})
	numberMap := make(map[string]struct{})

	for cursor.Next(ctx) {
		var userData entity.VeryUserEntity
		err := cursor.Decode(&userData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(GetDealersResponse{
				Status:  false,
				Message: "Failed to decode sales data: " + err.Error(),
			})
		}

		if isRegisteredBool {
			email[userData.Login.Email] = struct{}{}
		} else {
			if userData.Dealer != nil && len(userData.Dealer.ContactEmails) > 0 {
				email[userData.Dealer.ContactEmails[0]] = struct{}{}
			}
		}

		if userData.Dealer != nil {
			numberMap[userData.Dealer.MobileNumber.Number] = struct{}{}
			fullName[userData.Dealer.FirstName+" "+userData.Dealer.LastName] = struct{}{}
			noOfStores[int64(len(userData.Dealer.Stores))] = struct{}{}
		}
	}

	customResponse := DealersDataResponse{}

	switch typeParam {
	case "email":
		for e := range email {
			customResponse.Dealers = append(customResponse.Dealers, DealersResponse{Name: e})
		}
	case "number":
		for num := range numberMap {
			customResponse.Dealers = append(customResponse.Dealers, DealersResponse{Name: num})
		}
	case "fullName":
		for name := range fullName {
			customResponse.Dealers = append(customResponse.Dealers, DealersResponse{Name: name})
		}
	case "noOfStores":
		for count := range noOfStores {
			customResponse.Dealers = append(customResponse.Dealers, DealersResponse{
				Name:  fmt.Sprintf("%d", count),
				Count: count,
			})
		}
	}

	// Ensure Dealers array is initialized if empty
	if len(customResponse.Dealers) == 0 {
		customResponse.Dealers = []DealersResponse{}
	}

	return c.Status(fiber.StatusOK).JSON(GetDealersResponse{
		Status:  true,
		Message: "All data",
		Data: DealersDataResponse{
			Dealers: customResponse.Dealers,
		},
	})
}
