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
// @Param storeId query string false "storeId"
// @Produce json
// @Success 200 {object} district.DistrictListingResDto
// @Router /admin/stores/get-store-districts [get]
func FetchStoreDistricts(c *fiber.Ctx) error {

	districtColl := database.GetCollection("district")
	storeColl := database.GetCollection("store")
	userColl := database.GetCollection("user")

	storeId := c.Query("storeId", "")

	storeObjID, err := primitive.ObjectIDFromHex(storeId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictListingResDto{
			Status:  false,
			Message: "Invalid store ID format",
		})
	}

	cursor, err := districtColl.Find(ctx, bson.M{"isDeleted": false, "stores": storeObjID})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
			Status:  false,
			Message: "Failed to fetch districts: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var districts []entity.DistrictEntity
	if err = cursor.All(ctx, &districts); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
			Status:  false,
			Message: "Failed to decode districts: " + err.Error(),
		})
	}

	var allStoreIds []primitive.ObjectID
	var allDistrictIds []primitive.ObjectID
	storeSet := make(map[primitive.ObjectID]struct{})
	for _, dist := range districts {
		allDistrictIds = append(allDistrictIds, dist.Id)
		for _, storeID := range dist.Stores {
			if _, exists := storeSet[storeID]; !exists {
				allStoreIds = append(allStoreIds, storeID)
				storeSet[storeID] = struct{}{}
			}
		}
	}

	var dealerData entity.VeryUserEntity
	if len(districts) > 0 {
		err = userColl.FindOne(ctx, bson.M{"_id": districts[0].DealerId}).Decode(&dealerData)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(district.DistrictListingResDto{
				Status:  false,
				Message: "Failed to get dealer",
			})
		}
	}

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

		var storeEntities []entity.VeryNewStoreEntity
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

	districtManagersMap := make(map[primitive.ObjectID][]district.DistrictManagers)
	if len(allDistrictIds) > 0 {
		distrctMangerFilter := bson.M{
			"districtManager.districts": bson.M{
				"$in": allDistrictIds,
			},
			"status.isDeleted": false,
			"status.isBlocked": false,
			"status.registration.registrationRequestStatus": "accepted",
		}
		userCursor, err := userColl.Find(ctx, distrctMangerFilter)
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
				for _, districtID := range user.DistrictManager.Districts {
					districtManagersMap[districtID] = append(districtManagersMap[districtID], district.DistrictManagers{
						Id:   user.Id,
						Name: user.DistrictManager.FirstName + " " + user.DistrictManager.LastName,
					})
				}
			}
		}
	}

	var districtResList []district.DistrictListingRes
	for _, dist := range districts {
		var stores []district.Stores
		for _, storeID := range dist.Stores {
			if store, exists := storeMap[storeID]; exists {
				stores = append(stores, store)
			}
		}

		districtManagers := districtManagersMap[dist.Id]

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

	return c.Status(fiber.StatusOK).JSON(district.DistrictListingResDto{
		Status:             true,
		Message:            "Districts fetched successfully",
		DistrictListingRes: districtResList,
	})
}
