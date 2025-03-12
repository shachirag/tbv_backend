package masterAgent

import (
	"fmt"
	"tbvAssistant/database"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type GetMasterAgentsCustomResponse struct {
	MasterAgents []MasterAgentsResponse `json:"response,omitempty"`
}

type MasterAgentsResponse struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// @Summary Fetch masterAgents
// @Description Fetch masterAgents
// @Tags admin
// @Accept application/json
//
// @Param Authorization header string true "Authentication header"
// @Param type query string false "type (e.g., storeName, plan, carrier, etc.)"
//
// @Produce json
// @Success 200 {object} sales.GetSalesPaginationRes
// @Router /admin/masterAgents/get-masterAgent-keys [get]
func GetAllMasterAgentWithCustomResponse(c *fiber.Ctx) error {
	typeParam := c.Query("type", "")

	userColl := database.GetCollection("user")

	filter := bson.M{
		"status.isDeleted": false,
		"status.isBlocked": false,
		"status.registration.registrationRequestStatus": "accepted",
		"role": "masterAgent",
	}

	findOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := userColl.Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  false,
				"message": "No sales data found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch sales from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	noOfStores := make(map[int64]struct{})
	fullName := make(map[string]struct{})
	email := make(map[string]struct{})
	numberMap := make(map[string]struct{})

	for cursor.Next(ctx) {
		var userData entity.VeryUserEntity
		err := cursor.Decode(&userData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  false,
				"message": "Failed to decode sales data: " + err.Error(),
			})
		}

		if userData.MasterAgent != nil {
			numberMap[userData.MasterAgent.MobileNumber.Number] = struct{}{}
			fullName[userData.MasterAgent.FirstName+" "+userData.MasterAgent.LastName] = struct{}{}
			noOfStores[int64(len(userData.MasterAgent.Stores))] = struct{}{}
		}
		email[userData.Login.Email] = struct{}{}

	}

	customResponse := GetMasterAgentsCustomResponse{}

	switch typeParam {
	case "email":
		for e := range email {
			customResponse.MasterAgents = append(customResponse.MasterAgents, MasterAgentsResponse{
				Name: e,
			})
		}
	case "number":
		for num := range numberMap {
			customResponse.MasterAgents = append(customResponse.MasterAgents, MasterAgentsResponse{
				Name: num,
			})
		}
	case "fullName":
		for name := range fullName {
			customResponse.MasterAgents = append(customResponse.MasterAgents, MasterAgentsResponse{
				Name: name,
			})
		}
	case "noOfStores":
		for count := range noOfStores {
			customResponse.MasterAgents = append(customResponse.MasterAgents, MasterAgentsResponse{
				Name:  fmt.Sprintf("%d", count),
				Count: count,
			})
		}
	}

	if len(customResponse.MasterAgents) == 0 {
		customResponse.MasterAgents = []MasterAgentsResponse{}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "All data",
		"data":    customResponse,
	})
}
