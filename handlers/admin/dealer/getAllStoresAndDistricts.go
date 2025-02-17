package dealer

import (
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

	dealerId := c.Query("dealerId", "")

	dealerObjId, err := primitive.ObjectIDFromHex(dealerId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Invalid dealer ID format",
		})
	}

	filter := bson.M{
		"dealer.id":  dealerObjId,
		"isDeleted":  false,
		"districtId": bson.M{"$exists": false},
	}

	cursor, err := storeColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to fetch stores: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var stores []entity.VeryNewStoreEntity
	if err = cursor.All(ctx, &stores); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to decode stores: " + err.Error(),
		})
	}

	storesData := []dealer.StoresData{}
	for _, store := range stores {
		storesData = append(storesData, dealer.StoresData{
			Id:   store.Id,
			Name: store.BusinessName,
		})
	}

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

	var storeIds []primitive.ObjectID
	for _, district := range districts {
		storeIds = append(storeIds, district.Stores...)
	}

	storeMap := make(map[primitive.ObjectID]string)
	if len(storeIds) > 0 {
		storeFilter := bson.M{"_id": bson.M{"$in": storeIds}}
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

	districtStores := []dealer.DistrictsData{}
	for _, district := range districts {
		districtStoreData := []dealer.StoresData{}
		for _, storeId := range district.Stores {
			districtStoreData = append(districtStoreData, dealer.StoresData{
				Id:   storeId,
				Name: storeMap[storeId],
			})
		}

		districtStores = append(districtStores, dealer.DistrictsData{
			Id:     district.Id,
			Name:   district.Name,
			Stores: districtStoreData,
		})
	}

	return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictsAndStoresRes{
		Status:  true,
		Message: "Data fetched successfully",
		DistrictsAndStoresRes: dealer.DistrictsAndStoresRes{
			Stores:    storesData,
			Districts: districtStores,
		},
	})
}
