package district

import (
	"tbvAssistant/database"
	commonApis "tbvAssistant/dto/admin/commonApis"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch stores
// @Description Fetch stores
// @Tags district
// @Accept application/json
// @Produce json
// @Param roleId query string false "roleId"
// @Param search query string false "search"
// @Success 200 {object} commonApis.GetStoresRes
// @Router /customerAdmin/districts/get-unused-stores [get]
func FetchStoresInDitrictTab(c *fiber.Ctx) error {
	storeColl := database.GetCollection("store")

	roleId := c.Query("roleId", "")
	search := c.Query("search", "")

	roleObjID, err := primitive.ObjectIDFromHex(roleId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.GetStoresRes{
			Status:  false,
			Message: "Invalid ID format",
		})
	}

	filter := bson.M{
		"isDeleted": false,
		"dealer.id": roleObjID,
		"districtId": bson.M{
			"$exists": false,
		},
	}

	if search != "" {
		filter["businessName"] = primitive.Regex{Pattern: search, Options: "i"}
	}

	cursor, err := storeColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetStoresRes{
			Status:  false,
			Message: "Failed to fetch stores: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var stores []entity.VeryNewStoreEntity
	if err = cursor.All(ctx, &stores); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetStoresRes{
			Status:  false,
			Message: "Failed to decode stores: " + err.Error(),
		})
	}

	var storesData []commonApis.StoresRes
	for _, store := range stores {
		storesData = append(storesData, commonApis.StoresRes{
			Id:   store.Id,
			Name: store.BusinessName,
		})
	}

	if len(storesData) == 0 {
		return c.Status(fiber.StatusOK).JSON(commonApis.GetStoresRes{
			Status:    true,
			Message:   "No data found",
			StoresRes: []commonApis.StoresRes{},
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.GetStoresRes{
		Status:    true,
		Message:   "data fetched successfully",
		StoresRes: storesData,
	})
}
