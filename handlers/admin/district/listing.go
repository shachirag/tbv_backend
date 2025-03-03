package district

import (
	"context"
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
	ctx := context.Background()
	districtColl := database.GetCollection("district")
	storeColl := database.GetCollection("store")
	userColl := database.GetCollection("user")

	// Get dealerId from query params
	dealerId := c.Query("dealerId", "")
	dealerObjID, err := primitive.ObjectIDFromHex(dealerId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictListingResDto{
			Status:  false,
			Message: "Invalid dealer ID format",
		})
	}

	// Fetch dealer details
	var dealerData entity.VeryUserEntity
	err = userColl.FindOne(ctx, bson.M{"_id": dealerObjID}).Decode(&dealerData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictListingResDto{
			Status:  false,
			Message: "Failed to get dealer",
		})
	}

	// Fetch all districts for the dealer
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

	// Extract all store IDs from districts
	var storeIDs []primitive.ObjectID
	districtMap := make(map[primitive.ObjectID]entity.DistrictEntity)
	for _, dist := range districts {
		storeIDs = append(storeIDs, dist.Stores...)
		districtMap[dist.Id] = dist
	}

	// Fetch all stores in one query
	storeMap := make(map[primitive.ObjectID]district.Stores)
	var storeEntities []entity.StoreEntity
	storeCursor, err := storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": storeIDs}})
	if err == nil {
		if err = storeCursor.All(ctx, &storeEntities); err == nil {
			for _, store := range storeEntities {
				storeMap[store.Id] = district.Stores{
					Id:   store.Id,
					Name: store.BusinessName,
				}
			}
		}
		storeCursor.Close(ctx)
	}

	// Fetch all district managers in one query
	var districtManagersMap = make(map[primitive.ObjectID][]district.DistrictManagers)
	userCursor, err := userColl.Find(ctx, bson.M{"districtManager.stores": bson.M{"$in": storeIDs}})
	if err == nil {
		var users []entity.VeryUserEntity
		if err = userCursor.All(ctx, &users); err == nil {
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
		userCursor.Close(ctx)
	}

	// Prepare response
	var districtResList []district.DistrictListingRes
	for _, dist := range districts {
		var stores []district.Stores
		var districtManagers []district.DistrictManagers

		for _, storeID := range dist.Stores {
			if store, found := storeMap[storeID]; found {
				stores = append(stores, store)
			}
			if managers, found := districtManagersMap[storeID]; found {
				districtManagers = append(districtManagers, managers...)
			}
		}

		// Prepare dealer name
		dealerFirstName, dealerLastName := "", ""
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

	// Return final response
	return c.Status(fiber.StatusOK).JSON(district.DistrictListingResDto{
		Status:             true,
		Message:            "Districts fetched successfully",
		DistrictListingRes: districtResList,
	})
}
