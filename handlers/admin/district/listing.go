package district

import (
	"tbvAssistant/database"
	district "tbvAssistant/dto/admin/district"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch districts
// @Description Fetch all districts with store names and user details resolved
// @Tags admin
// @Accept application/json
// @Param dealerId query string false "dealerId"
// @Produce json
// @Success 200 {object} district.DistrictListingResDto
// @Router /customerAdmin/districts/get-all-districts [get]
func FetchDistricts(c *fiber.Ctx) error {
	districtColl := database.GetCollection("district")
	storeColl := database.GetCollection("store")
	userColl := database.GetCollection("user")

	dealerId := c.Query("dealerId", "")
	dealerObjID, err := primitive.ObjectIDFromHex(dealerId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictListingResDto{
			Status:  false,
			Message: "Invalid dealer ID format",
		})
	}

	var dealerData entity.VeryUserEntity
	err = userColl.FindOne(ctx, bson.M{"_id": dealerObjID}).Decode(&dealerData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictListingResDto{
			Status:  false,
			Message: "Failed to get dealer",
		})
	}

	var districts []entity.DistrictEntity
	cursor, err := districtColl.Find(ctx, bson.M{"isDeleted": false, "dealerId": dealerObjID})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
			Status:  false,
			Message: "Failed to fetch districts: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &districts); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
			Status:  false,
			Message: "Failed to decode districts: " + err.Error(),
		})
	}

	// Collect all store IDs from districts for batch fetching
	var allStoreIds []primitive.ObjectID
	storeSet := make(map[primitive.ObjectID]struct{})
	for _, dist := range districts {
		for _, storeID := range dist.Stores {
			if _, exists := storeSet[storeID]; !exists {
				allStoreIds = append(allStoreIds, storeID)
				storeSet[storeID] = struct{}{}
			}
		}
	}

	// Fetch all stores in a single query
	storeMap := make(map[primitive.ObjectID]district.Stores)
	if len(allStoreIds) > 0 {
		storeCursor, err := storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": allStoreIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
				Status:  false,
				Message: "Failed to fetch stores: " + err.Error(),
			})
		}
		defer storeCursor.Close(ctx)

		var storeEntities []entity.StoreEntity
		if err = storeCursor.All(ctx, &storeEntities); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
				Status:  false,
				Message: "Failed to decode stores: " + err.Error(),
			})
		}

		for _, store := range storeEntities {
			storeMap[store.Id] = district.Stores{
				Id:   store.Id,
				Name: store.BusinessName,
			}
		}
	}

	// Fetch all district managers in a single query
	var districtManagersMap = make(map[primitive.ObjectID][]district.DistrictManagers)
	if len(allStoreIds) > 0 {
		userCursor, err := userColl.Find(ctx, bson.M{"districtManager.stores": bson.M{"$in": allStoreIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
				Status:  false,
				Message: "Failed to fetch district managers: " + err.Error(),
			})
		}
		defer userCursor.Close(ctx)

		var users []entity.VeryUserEntity
		if err = userCursor.All(ctx, &users); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
				Status:  false,
				Message: "Failed to decode district managers: " + err.Error(),
			})
		}

		for _, user := range users {
			if user.DistrictManager != nil {
				for _, storeID := range user.DistrictManager.Stores {
					districtManagersMap[storeID] = append(districtManagersMap[storeID], district.DistrictManagers{
						Id:   user.Id,
						Name: user.DistrictManager.FirstName + " " + user.DistrictManager.LastName,
					})
				}
			}
		}
	}

	// Build response using pre-fetched data
	var districtResList []district.DistrictListingRes
	for _, dist := range districts {
		var stores []district.Stores
		for _, storeID := range dist.Stores {
			if store, exists := storeMap[storeID]; exists {
				stores = append(stores, store)
			}
		}

		var districtManagers []district.DistrictManagers
		for _, storeID := range dist.Stores {
			if managers, exists := districtManagersMap[storeID]; exists {
				districtManagers = append(districtManagers, managers...)
			}
		}

		dealerFirstName := ""
		dealerLastName := ""
		if dealerData.Dealer != nil {
			dealerFirstName = dealerData.Dealer.FirstName
			dealerLastName = dealerData.Dealer.LastName
		}

		districtResList = append(districtResList, district.DistrictListingRes{
			Id:   dist.Id,
			Name: dist.Name,
			Dealer: district.Dealer{
				Id:   dealerData.Id,
				Name: dealerFirstName + " " + dealerLastName,
			},
			Stores:           stores,
			DistrictManagers: districtManagers,
		})
	}

	return c.Status(fiber.StatusOK).JSON(district.DistrictListingResDto{
		Status:             true,
		Message:            "Districts fetched successfully",
		DistrictListingRes: districtResList,
	})
}
