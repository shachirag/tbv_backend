package district

// import (
// 	"tbvAssistant/database"
// 	district "tbvAssistant/dto/admin/district"
// 	"tbvAssistant/entity"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// // @Summary Fetch districts
// // @Description Fetch all districts with store names and user details resolved
// // @Tags admin
// // @Accept application/json
// // @Param storeId query string false "storeId"
// // @Produce json
// // @Success 200 {object} district.DistrictListingResDto
// // @Router /admin/stores/get-all-districts [get]
// func FetchStoreDistricts(c *fiber.Ctx) error {
// 	storeColl := database.GetCollection("store")

// 	roleId := c.Query("roleId", "")
// 	search := c.Query("search", "")

// 	roleObjID, err := primitive.ObjectIDFromHex(roleId)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictListingResDto{
// 			Status:  false,
// 			Message: "Invalid ID format",
// 		})
// 	}

// 	userFilter := bson.M{
// 		"_id": roleObjID,
// 	}

// 	var user entity.VeryUserEntity
// 	err = database.GetCollection("user").FindOne(ctx, userFilter).Decode(&user)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictListingResDto{
// 			Status:  false,
// 			Message: "failed to get user",
// 		})
// 	}

// 	var storeIds []primitive.ObjectID
// 	if user.Dealer != nil && len(user.Dealer.Stores) > 0 {
// 		storeIds = user.Dealer.Stores
// 	} else {
// 		return c.Status(fiber.StatusOK).JSON(district.DistrictListingResDto{
// 			Status:             true,
// 			Message:            "No stores associated with user",
// 			DistrictListingRes: []district.DistrictListingRes{},
// 		})
// 	}

// 	// Build store filter
// 	storeFilter := bson.M{"_id": bson.M{"$in": storeIds}}
// 	if search != "" {
// 		storeFilter["businessName"] = bson.M{"$regex": search, "$options": "i"}
// 	}

// 	cursor, err := storeColl.Find(ctx, storeFilter)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
// 			Status:  false,
// 			Message: "Failed to fetch stores: " + err.Error(),
// 		})
// 	}
// 	defer cursor.Close(ctx)

// 	var stores []entity.VeryNewStoreEntity
// 	if err = cursor.All(ctx, &stores); err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
// 			Status:  false,
// 			Message: "Failed to decode stores: " + err.Error(),
// 		})
// 	}

// 	var storesData []district.DistrictListingRes
// 	for _, store := range stores {
// 		storesData = append(storesData, district.DistrictListingRes{
// 			Id:   store.Id,
// 			Name: store.BusinessName,
// 		})
// 	}

// 	if len(storesData) == 0 {
// 		return c.Status(fiber.StatusOK).JSON(district.DistrictListingResDto{
// 			Status:             true,
// 			Message:            "No data found",
// 			DistrictListingRes: []district.DistrictListingRes{},
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(district.DistrictListingResDto{
// 		Status:             true,
// 		Message:            "Districts fetched successfully",
// 		// DistrictListingRes: districtsRes,
// 	})
// }

// // package district

// // import (
// // 	"tbvAssistant/database"
// // 	district "tbvAssistant/dto/admin/district"
// // 	"tbvAssistant/entity"

// // 	"github.com/gofiber/fiber/v2"
// // 	"go.mongodb.org/mongo-driver/bson"
// // 	"go.mongodb.org/mongo-driver/bson/primitive"
// // )

// // // @Summary Fetch districts
// // // @Description Fetch all districts with store names and user details resolved
// // // @Tags admin
// // // @Accept application/json
// // // @Param storeId query string false "storeId"
// // // @Produce json
// // // @Success 200 {object} district.DistrictListingResDto
// // // @Router /admin/stores/get-all-districts [get]
// // func FetchStoreDistricts(c *fiber.Ctx) error {
// // 	districtColl := database.GetCollection("district")
// // 	storeColl := database.GetCollection("store")
// // 	userColl := database.GetCollection("user")
// // 	dealerId := c.Query("dealerId", "")

// // 	dealerObjID, err := primitive.ObjectIDFromHex(dealerId)
// // 	if err != nil {
// // 		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictListingResDto{
// // 			Status:  false,
// // 			Message: "Invalid ID format",
// // 		})
// // 	}

// // 	cursor, err := districtColl.Find(ctx, bson.M{"isDeleted": false, "stores": dealerObjID})
// // 	if err != nil {
// // 		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
// // 			Status:  false,
// // 			Message: "Failed to fetch districts: " + err.Error(),
// // 		})
// // 	}
// // 	defer cursor.Close(ctx)

// // 	var districts []entity.DistrictEntity
// // 	if err = cursor.All(ctx, &districts); err != nil {
// // 		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
// // 			Status:  false,
// // 			Message: "Failed to decode districts: " + err.Error(),
// // 		})
// // 	}

// // 	storeIdsMap := map[primitive.ObjectID]struct{}{}
// // 	userIdsMap := map[primitive.ObjectID]struct{}{}

// // 	for _, districtData := range districts {
// // 		for _, storeId := range districtData.Stores {
// // 			storeIdsMap[storeId] = struct{}{}
// // 		}
// // 		userIdsMap[districtData.DealerId] = struct{}{}
// // 		for _, districtManagerId := range districtData.DistrictManagers {
// // 			userIdsMap[districtManagerId] = struct{}{}
// // 		}
// // 	}

// // 	var storeIds, userIds []primitive.ObjectID
// // 	for id := range storeIdsMap {
// // 		storeIds = append(storeIds, id)
// // 	}
// // 	for id := range userIdsMap {
// // 		userIds = append(userIds, id)
// // 	}

// // 	storeMap := make(map[primitive.ObjectID]string)
// // 	if len(storeIds) > 0 {
// // 		cursor, err = storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": storeIds}})
// // 		if err != nil {
// // 			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
// // 				Status:  false,
// // 				Message: "Failed to fetch stores: " + err.Error(),
// // 			})
// // 		}
// // 		defer cursor.Close(ctx)

// // 		var stores []entity.StoreEntity
// // 		if err = cursor.All(ctx, &stores); err != nil {
// // 			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
// // 				Status:  false,
// // 				Message: "Failed to decode stores: " + err.Error(),
// // 			})
// // 		}
// // 		for _, store := range stores {
// // 			storeMap[store.Id] = store.BusinessName
// // 		}
// // 	}

// // 	userMap := make(map[primitive.ObjectID]string)
// // 	if len(userIds) > 0 {
// // 		cursor, err = userColl.Find(ctx, bson.M{"_id": bson.M{"$in": userIds}})
// // 		if err != nil {
// // 			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
// // 				Status:  false,
// // 				Message: "Failed to fetch users: " + err.Error(),
// // 			})
// // 		}
// // 		defer cursor.Close(ctx)

// // 		var users []entity.VeryUserEntity
// // 		if err = cursor.All(ctx, &users); err != nil {
// // 			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictListingResDto{
// // 				Status:  false,
// // 				Message: "Failed to decode users: " + err.Error(),
// // 			})
// // 		}
// // 		for _, user := range users {
// // 			if user.Role == "dealer" {
// // 				userMap[user.Id] = user.Dealer.FirstName + " " + user.Dealer.LastName
// // 			} else if user.Role == "districtManager" {
// // 				userMap[user.Id] = user.DistrictManager.FirstName + " " + user.DistrictManager.LastName
// // 			}
// // 		}
// // 	}

// // 	var districtsRes []district.DistrictListingRes
// // 	for _, districtData := range districts {
// // 		var districtStores []district.Stores
// // 		for _, storeId := range districtData.Stores {
// // 			if name, exists := storeMap[storeId]; exists {
// // 				districtStores = append(districtStores, district.Stores{
// // 					Id:   storeId,
// // 					Name: name,
// // 				})
// // 			}
// // 		}

// // 		var districtManagers []district.DistrictManagers
// // 		for _, districtManagerId := range districtData.DistrictManagers {
// // 			if name, exists := userMap[districtManagerId]; exists {
// // 				districtManagers = append(districtManagers, district.DistrictManagers{
// // 					Id:   districtManagerId,
// // 					Name: name,
// // 				})
// // 			}
// // 		}

// // 		dealer := district.Dealer{}
// // 		if dealerName, exists := userMap[districtData.DealerId]; exists {
// // 			dealer = district.Dealer{
// // 				Id:   districtData.DealerId,
// // 				Name: dealerName,
// // 			}
// // 		}

// // 		districtsRes = append(districtsRes, district.DistrictListingRes{
// // 			Id:               districtData.Id,
// // 			Name:             districtData.Name,
// // 			Dealer:           dealer,
// // 			Stores:           districtStores,
// // 			DistrictManagers: districtManagers,
// // 		})
// // 	}

// // 	return c.Status(fiber.StatusOK).JSON(district.DistrictListingResDto{
// // 		Status:             true,
// // 		Message:            "Districts fetched successfully",
// // 		DistrictListingRes: districtsRes,
// // 	})
// // }
