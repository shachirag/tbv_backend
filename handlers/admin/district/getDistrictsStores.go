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
	districtColl := database.GetCollection("district")

	roleId := c.Query("roleId", "")
	search := c.Query("search", "")

	roleObjID, err := primitive.ObjectIDFromHex(roleId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.GetStoresRes{
			Status:  false,
			Message: "Invalid ID format",
		})
	}

	userFilter := bson.M{"_id": roleObjID}
	var user entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, userFilter).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.GetStoresRes{
			Status:  false,
			Message: "Failed to get user",
		})
	}

	var storeIds []primitive.ObjectID
	if user.Dealer != nil && len(user.Dealer.Stores) > 0 {
		storeIds = user.Dealer.Stores
	} else {
		return c.Status(fiber.StatusOK).JSON(commonApis.GetStoresRes{
			Status:    true,
			Message:   "No stores associated with user",
			StoresRes: []commonApis.StoresRes{},
		})
	}

	var assignedStoreIds []primitive.ObjectID
	districtCursor, err := districtColl.Find(ctx, bson.M{"isDeleted": false})
	if err == nil {
		var districts []entity.DistrictEntity
		if err := districtCursor.All(ctx, &districts); err == nil {
			for _, dist := range districts {
				assignedStoreIds = append(assignedStoreIds, dist.Stores...)
			}
		}
	}
	districtStoreMap := make(map[primitive.ObjectID]bool)
	for _, storeID := range assignedStoreIds {
		districtStoreMap[storeID] = true
	}

	storeFilter := bson.M{"_id": bson.M{"$in": storeIds}}
	if search != "" {
		storeFilter["businessName"] = bson.M{"$regex": search, "$options": "i"}
	}

	cursor, err := storeColl.Find(ctx, storeFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetStoresRes{
			Status:  false,
			Message: "Failed to fetch stores: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var storesData []commonApis.StoresRes
	for cursor.Next(ctx) {
		var store entity.VeryNewStoreEntity
		if err := cursor.Decode(&store); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetStoresRes{
				Status:  false,
				Message: "Failed to decode store data",
			})
		}

		isAlreadyInDistrict := districtStoreMap[store.Id]

		storesData = append(storesData, commonApis.StoresRes{
			Id:                  store.Id,
			Name:                store.BusinessName,
			TspId:               store.TspId,
			IsAlreadyInDistrict: isAlreadyInDistrict,
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.GetStoresRes{
		Status:    true,
		Message:   "Data fetched successfully",
		StoresRes: storesData,
	})
}
