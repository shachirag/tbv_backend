package storeHandlers

import (
	"tbvAssistant/database"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type GetStoresCustomResponse struct {
	Stores []StoresResponse `json:"response,omitempty"`
}

type StoresResponse struct {
	Name  string `json:"name"`
	// Count int64  `json:"count"`
}

// @Summary Fetch Stores
// @Description Fetch Stores
// @Tags admin
// @Accept application/json
//
// @Param Authorization header string true "Authentication header"
// @Param type query string false "type (e.g., storeName, plan, carrier, etc.)"
//
// @Produce json
// @Success 200 {object} sales.GetSalesPaginationRes
// @Router /admin/stores/get-store-keys [get]
func GetAllStoresWithCustomResponse(c *fiber.Ctx) error {
	typeParam := c.Query("type", "")

	storeColl := database.GetCollection("store")

	filter := bson.M{
		"isDeleted": false,
	}

	findOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := storeColl.Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  false,
				"message": "No store data found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch store from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	businessName := make(map[string]struct{})
	email := make(map[string]struct{})
	dealer := make(map[string]struct{})
	masterAgent := make(map[string]struct{})
	tspId := make(map[string]struct{})

	for cursor.Next(ctx) {
		var storeData entity.VeryNewStoreEntity
		err := cursor.Decode(&storeData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  false,
				"message": "Failed to decode stores data: " + err.Error(),
			})
		}

		email[storeData.StoreEmail] = struct{}{}
		businessName[storeData.BusinessName] = struct{}{}
		dealer[storeData.Dealer.FirstName+" "+storeData.Dealer.LastName] = struct{}{}
		masterAgent[storeData.MasterAgent.FirstName+" "+storeData.MasterAgent.LastName] = struct{}{}
		tspId[storeData.TspId] = struct{}{}
	}

	customResponse := GetStoresCustomResponse{}

	switch typeParam {
	case "email":
		for e := range email {
			customResponse.Stores = append(customResponse.Stores, StoresResponse{
				Name: e,
			})
		}
	case "businessName":
		for num := range businessName {
			customResponse.Stores = append(customResponse.Stores, StoresResponse{
				Name: num,
			})
		}
	case "dealer":
		for name := range dealer {
			customResponse.Stores = append(customResponse.Stores, StoresResponse{
				Name: name,
			})
		}
	case "masterAgent":
		for name := range masterAgent {
			customResponse.Stores = append(customResponse.Stores, StoresResponse{
				Name: name,
			})
		}
	case "tspId":
		for name := range tspId {
			customResponse.Stores = append(customResponse.Stores, StoresResponse{
				Name: name,
			})
		}
	}

	if len(customResponse.Stores) == 0 {
		customResponse.Stores = []StoresResponse{}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "All data",
		"data":    customResponse,
	})
}
