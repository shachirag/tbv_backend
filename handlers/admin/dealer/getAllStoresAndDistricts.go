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

	userStoreIds := []primitive.ObjectID{}
	if user.Dealer != nil {
		userStoreIds = user.Dealer.Stores
	}

	var districtDetails []dealer.DistrictsData
	var standaloneStoreIds []primitive.ObjectID
	districtDetails, standaloneStoreIds, err = fetchDistrictsByStoresDealer(userStoreIds, searchQuery)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
			Status:  false,
			Message: "Failed to fetch district details: " + err.Error(),
		})
	}

	var storeDetails []dealer.StoresData
	if len(standaloneStoreIds) > 0 {
		storeDetails, err = fetchStoresByIdsDealer(standaloneStoreIds, searchQuery)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictsAndStoresRes{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictsAndStoresRes{
		Status:  true,
		Message: "Data fetched successfully",
		DistrictsAndStoresRes: dealer.DistrictsAndStoresRes{
			Stores:    storeDetails,
			Districts: districtDetails,
		},
	})
}

func fetchDistrictsByStoresDealer(storeIds []primitive.ObjectID, searchQuery string) ([]dealer.DistrictsData, []primitive.ObjectID, error) {
	var districtDetails []dealer.DistrictsData
	var standaloneStores []primitive.ObjectID
	collection := database.GetCollection("district")
	if len(storeIds) == 0 {
		return []dealer.DistrictsData{}, storeIds, nil
	}
	filter := bson.M{"stores": bson.M{"$in": storeIds}, "isDeleted": false}
	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, nil, err
	}
	defer cursor.Close(ctx)

	districtStoreMap := make(map[primitive.ObjectID]bool)
	var allDistrictStores []primitive.ObjectID

	for cursor.Next(ctx) {
		var district entity.DistrictEntity
		if err := cursor.Decode(&district); err != nil {
			return nil, nil, err
		}
		var districtStores []dealer.StoresData
		for _, storeID := range district.Stores {
			districtStores = append(districtStores, dealer.StoresData{
				Id:   storeID,
				Name: "",
			})
			districtStoreMap[storeID] = true
			allDistrictStores = append(allDistrictStores, storeID)
		}
		districtDetails = append(districtDetails, dealer.DistrictsData{
			Id:     district.Id,
			Name:   district.Name,
			Stores: districtStores,
		})
	}

	if len(districtDetails) == 0 {
		return []dealer.DistrictsData{}, storeIds, nil
	}

	storeCollection := database.GetCollection("store")
	storeFilter := bson.M{"_id": bson.M{"$in": allDistrictStores}}
	if searchQuery != "" {
		storeFilter["businessName"] = bson.M{"$regex": searchQuery, "$options": "i"}
	}
	storeCursor, err := storeCollection.Find(ctx, storeFilter)
	if err != nil {
		return nil, nil, err
	}
	defer storeCursor.Close(ctx)

	storeDataMap := make(map[primitive.ObjectID]struct {
		Name  string
		TspId string // 🟢 Use interface{} to handle different data types
	})
	for storeCursor.Next(ctx) {
		var store entity.VeryNewStoreEntity
		if err := storeCursor.Decode(&store); err != nil {
			return nil, nil, err
		}
		storeDataMap[store.Id] = struct {
			Name  string
			TspId string
		}{
			Name:  store.BusinessName,
			TspId: store.TspId,
		}
	}

	for i, district := range districtDetails {
		for j, store := range district.Stores {
			if data, exists := storeDataMap[store.Id]; exists {
				districtDetails[i].Stores[j].Name = data.Name
				districtDetails[i].Stores[j].TspId = data.TspId
			}
		}
	}

	for _, id := range storeIds {
		if !districtStoreMap[id] {
			standaloneStores = append(standaloneStores, id)
		}
	}

	return districtDetails, standaloneStores, nil
}

func fetchStoresByIdsDealer(userStoreIds []primitive.ObjectID, searchQuery string) ([]dealer.StoresData, error) {
	storeColl := database.GetCollection("store")
	filter := bson.M{
		"_id": bson.M{
			"$in": userStoreIds,
		},
		"isDeleted": false,
	}

	if searchQuery != "" {
		filter["businessName"] = bson.M{"$regex": searchQuery, "$options": "i"}
	}

	cursor, err := storeColl.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var stores []entity.VeryNewStoreEntity
	if err := cursor.All(ctx, &stores); err != nil {
		return nil, err
	}

	var storeList []dealer.StoresData
	for _, store := range stores {
		storeList = append(storeList, dealer.StoresData{
			Id:    store.Id,
			Name:  store.BusinessName,
			TspId: store.TspId,
		})
	}

	return storeList, nil
}
