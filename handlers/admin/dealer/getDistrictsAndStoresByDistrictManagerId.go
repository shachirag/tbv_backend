package dealer

import (
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/dto/admin/inbox"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch district and store by district manager Id
// @Description Fetch district and store by district manager Id
// @Tags admin
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Param districtManagerId query string true "districtManagerId"
// @Produce json
// @Success 200 {object} dealer.DistrictsAndStoresByDistrictManagerRes
// @Router /admin/dealers/get-districts-stores-by-districtManager [get]
func FetchDistrictsStoresByDistrictManager(c *fiber.Ctx) error {
	id := c.Query("districtManagerId", "")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.DistrictsAndStoresByDistrictManagerRes{
			Status:  false,
			Message: "districtManagerId is mandatory",
		})
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.DistrictsAndStoresByDistrictManagerRes{
			Status:  false,
			Message: "Invalid ID format",
		})
	}

	var userData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": objID}).Decode(&userData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(dealer.DistrictsAndStoresByDistrictManagerRes{
				Status:  false,
				Message: "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.DistrictsAndStoresByDistrictManagerRes{
			Status:  false,
			Message: "Failed to fetch user data: " + err.Error(),
		})
	}

	userStoreIds := []primitive.ObjectID{}
	if userData.DistrictManager != nil {
		userStoreIds = userData.DistrictManager.Stores
	}

	var districtDetails []dealer.DistrictManagerDistrictStores
	var standaloneStoreIds []primitive.ObjectID
	districtDetails, standaloneStoreIds, err = fetchDistrictsByStores(userStoreIds)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "Failed to fetch district details: " + err.Error(),
		})
	}

	var storeDetails []dealer.DistrictManagerSimpleStores
	if len(standaloneStoreIds) > 0 {
		storeDetails, err = fetchStoresByIdsDetail(standaloneStoreIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(dealer.DistrictsAndStoresByDistrictManagerRes{
		Status:  true,
		Message: "Data retrieved successfully",
		Data: dealer.GetDistrictsAndStoresByDistrictManagerRes{
			Stores:         storeDetails,
			DistrictStores: districtDetails,
		},
	})
}

func fetchDistrictsByStores(storeIds []primitive.ObjectID) ([]dealer.DistrictManagerDistrictStores, []primitive.ObjectID, error) {
	var districtDetails []dealer.DistrictManagerDistrictStores
	var standaloneStores []primitive.ObjectID
	collection := database.GetCollection("district")
	if len(storeIds) == 0 {
		return []dealer.DistrictManagerDistrictStores{}, storeIds, nil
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
		var districtStores []dealer.DistrictManagerStores
		for _, storeID := range district.Stores {
			districtStores = append(districtStores, dealer.DistrictManagerStores{
				Id:           storeID,
				BusinessName: "",
			})
			districtStoreMap[storeID] = true
			allDistrictStores = append(allDistrictStores, storeID)
		}
		districtDetails = append(districtDetails, dealer.DistrictManagerDistrictStores{
			Id:     district.Id,
			Name:   district.Name,
			Stores: districtStores,
		})
	}

	if len(districtDetails) == 0 {
		return []dealer.DistrictManagerDistrictStores{}, storeIds, nil
	}

	storeCollection := database.GetCollection("store")
	storeFilter := bson.M{"_id": bson.M{"$in": allDistrictStores}}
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
				districtDetails[i].Stores[j].BusinessName = data.Name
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

func fetchStoresByIdsDetail(userStoreIds []primitive.ObjectID) ([]dealer.DistrictManagerSimpleStores, error) {
	storeColl := database.GetCollection("store")
	filter := bson.M{
		"_id": bson.M{
			"$in": userStoreIds,
		},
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

	var storeList []dealer.DistrictManagerSimpleStores
	for _, store := range stores {
		storeList = append(storeList, dealer.DistrictManagerSimpleStores{
			Id:           store.Id,
			BusinessName: store.BusinessName,
		})
	}

	return storeList, nil
}
