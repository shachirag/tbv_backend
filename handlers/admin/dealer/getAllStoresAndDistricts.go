package dealer

import (
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch Dealers' Districts And Stores
// @Description Fetches stores assigned to a dealer and categorizes them based on whether they belong to a district or not.
// @Tags admin
// @Accept application/json
// @Produce json
// @Param dealerId query string true "Dealer ID"
// @Param search query string false "Search store by name"
// @Success 200 {object} dealer.GetDistrictsAndStoresRes
// @Router /admin/dealers/get-unused-district-and-stores [get]
func FetchDealersDistrictsAndStores(c *fiber.Ctx) error {

	storeColl := database.GetCollection("store")
	districtColl := database.GetCollection("district")
	userColl := database.GetCollection("user")

	dealerId := c.Query("dealerId", "")
	searchQuery := c.Query("search", "")

	dealerObjId, err := primitive.ObjectIDFromHex(dealerId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Invalid dealer ID format",
		})
	}

	var user entity.VeryUserEntity
	err = userColl.FindOne(ctx, bson.M{"_id": dealerObjId}).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to get user: " + err.Error(),
		})
	}

	if len(user.Dealer.Stores) == 0 {
		return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  true,
			Message: "No stores found for this dealer",
			DistrictsAndStoresRes: dealer.DistrictsAndStoresRes{
				Stores:    []dealer.StoresData{},
				Districts: []dealer.DistrictsData{},
			},
		})
	}

	districtCursor, err := districtColl.Find(ctx, bson.M{"isDeleted": false, "dealerId": dealerObjId, "stores": bson.M{"$in": user.Dealer.Stores}})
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

	storeIdsInDistricts := make(map[primitive.ObjectID]bool)
	for _, district := range districts {
		for _, storeId := range district.Stores {
			storeIdsInDistricts[storeId] = true
		}
	}

	// Fetch all stores assigned to dealer
	storeFilter := bson.M{"_id": bson.M{"$in": user.Dealer.Stores}}
	if searchQuery != "" {
		storeFilter["businessName"] = bson.M{"$regex": searchQuery, "$options": "i"}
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

	// Prepare response data
	var districtStores []dealer.DistrictsData
	var standaloneStores []dealer.StoresData

	// Store map for easy lookup
	storeMap := make(map[primitive.ObjectID]string)
	for _, store := range stores {
		storeMap[store.Id] = store.BusinessName
	}

	// Categorize stores into districts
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
		if len(districtStoreData) > 0 {
			districtStores = append(districtStores, dealer.DistrictsData{
				Id:     district.Id,
				Name:   district.Name,
				Stores: districtStoreData,
			})
		}
	}

	// Collect standalone stores (not part of any district)
	for _, store := range stores {
		if _, exists := storeIdsInDistricts[store.Id]; !exists {
			standaloneStores = append(standaloneStores, dealer.StoresData{
				Id:   store.Id,
				Name: store.BusinessName,
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictsAndStoresRes{
		Status:  true,
		Message: "Data fetched successfully",
		DistrictsAndStoresRes: dealer.DistrictsAndStoresRes{
			Stores:    standaloneStores,
			Districts: districtStores,
		},
	})
}
