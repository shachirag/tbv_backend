package dealer

import (
	"context"
	"fmt"
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch FetchDealersDistrictsAndStores
// @Description Fetch FetchDealersDistrictsAndStores
// @Tags admin
// @Accept application/json
// @Produce json
// @Param dealerId query string true "dealerId"
// @Success 200 {object} dealer.GetDistrictsAndStoresRes
// @Router /admin/dealers/get-unused-district-and-stores [get]
func FetchDealersDistrictsAndStores(c *fiber.Ctx) error {
	storeColl := database.GetCollection("store")
	districtColl := database.GetCollection("district")
	ctx := context.TODO()

	dealerId := c.Query("dealerId", "")
	dealerObjId, err := primitive.ObjectIDFromHex(dealerId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Invalid dealer ID format",
		})
	}

	// Fetch stores assigned to dealer
	storeFilter := bson.M{
		"dealer.id": dealerObjId,
		"isDeleted": false,
	}
	storeCursor, err := storeColl.Find(ctx, storeFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to fetch stores: " + err.Error(),
		})
	}
	defer storeCursor.Close(ctx)

	var stores []entity.VeryNewStoreEntity
	if err = storeCursor.All(ctx, &stores); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to decode stores: " + err.Error(),
		})
	}

	// Fetch districts assigned to dealer
	districtCursor, err := districtColl.Find(ctx, bson.M{"dealerId": dealerObjId})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to fetch districts: " + err.Error(),
		})
	}
	defer districtCursor.Close(ctx)

	var districts []entity.DistrictEntity
	if err = districtCursor.All(ctx, &districts); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to decode districts: " + err.Error(),
		})
	}

	// Extract store IDs present in districts
	storeIdsInDistricts := make(map[primitive.ObjectID]bool)
	for _, district := range districts {
		for _, storeId := range district.Stores {
			storeIdsInDistricts[storeId] = true
		}
	}

	// Filter out stores not present in districts
	var storesData []dealer.StoresData
	for _, store := range stores {
		if _, exists := storeIdsInDistricts[store.Id]; !exists {
			storesData = append(storesData, dealer.StoresData{
				Id:   store.Id,
				Name: store.BusinessName,
			})
		}
	}

	// Convert map keys to slice for MongoDB query
	storeIdSlice := make([]primitive.ObjectID, 0, len(storeIdsInDistricts))
	for storeId := range storeIdsInDistricts {
		storeIdSlice = append(storeIdSlice, storeId)
	}

	// Fetch store names for district stores
	storeMap := make(map[primitive.ObjectID]string)
	if len(storeIdSlice) > 0 {
		fmt.Println(storeIdSlice) // Debugging output

		storeFilter := bson.M{"_id": bson.M{"$in": storeIdSlice}}
		storeCursor, err := storeColl.Find(ctx, storeFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
				Status:  false,
				Message: "Failed to fetch district stores: " + err.Error(),
			})
		}
		defer storeCursor.Close(ctx)

		var districtStores []entity.VeryNewStoreEntity
		if err = storeCursor.All(ctx, &districtStores); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
				Status:  false,
				Message: "Failed to decode district stores: " + err.Error(),
			})
		}

		for _, store := range districtStores {
			storeMap[store.Id] = store.BusinessName
		}
	}

	// Construct district store data
	var districtStores []dealer.DistrictsData
	for _, district := range districts {
		var districtStoreData []dealer.StoresData
		for _, storeId := range district.Stores {
			if storeName, exists := storeMap[storeId]; exists {
				districtStoreData = append(districtStoreData, dealer.StoresData{
					Id:   storeId,
					Name: storeName,
				})
			}
		}

		districtStores = append(districtStores, dealer.DistrictsData{
			Id:     district.Id,
			Name:   district.Name,
			Stores: districtStoreData,
		})
	}

	// Return response
	return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictsAndStoresRes{
		Status:  true,
		Message: "Data fetched successfully",
		DistrictsAndStoresRes: dealer.DistrictsAndStoresRes{
			Stores:    storesData,
			Districts: districtStores,
		},
	})
}
