package userRoleHandlers

// import (
// 	"context"
// 	"tbvAssistant/database"
// 	dealer "tbvAssistant/dto/admin/dealer"
// 	"tbvAssistant/entity"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// var ctx = context.Background()

// // @Summary Fetch districts stores
// // @Description Fetch districts stores
// // @Tags admin
// // @Accept application/json
// // @Produce json
// // @Success 200 {object} dealer.DistrictStoresResDto
// // @Router /customerAdmin/userRole/fetchDistrictStores [get]
// func FetchDistrictStores(c *fiber.Ctx) error {
// 	districtColl := database.GetCollection("district")
// 	storeColl := database.GetCollection("store")

// 	cursor, err := districtColl.Find(ctx, bson.M{"isDeleted": false})
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(dealer.DistrictStoresResDto{
// 			Status:  false,
// 			Message: "Failed to fetch districts: " + err.Error(),
// 		})
// 	}
// 	defer cursor.Close(ctx)

// 	var districts []entity.DistrictEntity
// 	if err = cursor.All(ctx, &districts); err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(dealer.DistrictStoresResDto{
// 			Status:  false,
// 			Message: "Failed to decode districts: " + err.Error(),
// 		})
// 	}

// 	storeIdsMap := map[primitive.ObjectID]struct{}{}

// 	for _, districtData := range districts {
// 		for _, storeId := range districtData.Stores {
// 			storeIdsMap[storeId] = struct{}{}
// 		}
// 	}

// 	var storeIds []primitive.ObjectID
// 	for id := range storeIdsMap {
// 		storeIds = append(storeIds, id)
// 	}

// 	storeMap := make(map[primitive.ObjectID]string)
// 	if len(storeIds) > 0 {
// 		cursor, err = storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": storeIds}})
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(dealer.DistrictStoresResDto{
// 				Status:  false,
// 				Message: "Failed to fetch stores: " + err.Error(),
// 			})
// 		}
// 		defer cursor.Close(ctx)

// 		var stores []entity.StoreEntity
// 		if err = cursor.All(ctx, &stores); err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(dealer.DistrictStoresResDto{
// 				Status:  false,
// 				Message: "Failed to decode stores: " + err.Error(),
// 			})
// 		}

// 		for _, store := range stores {
// 			storeMap[store.Id] = store.BusinessName
// 		}
// 	}

// 	var districtsRes []dealer.DistrictStoresRes
// 	for _, districtData := range districts {
// 		var districtStores []dealer.DistrictStores
// 		for _, storeId := range districtData.Stores {
// 			if name, exists := storeMap[storeId]; exists {
// 				districtStores = append(districtStores, dealer.DistrictStores{
// 					Id:   storeId,
// 					Name: name,
// 				})
// 			}
// 		}

// 		districtsRes = append(districtsRes, dealer.DistrictStoresRes{
// 			Id:     districtData.Id,
// 			Name:   districtData.Name,
// 			Stores: districtStores,
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(dealer.DistrictStoresResDto{
// 		Status:            true,
// 		Message:           "Districts fetched successfully",
// 		DistrictStoresRes: districtsRes,
// 	})
// }
