package district

// import (
// 	"tbvAssistant/database"
// 	"tbvAssistant/dto/admin/district"
// 	"tbvAssistant/entity"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// // @Summary Fetch stores
// // @Description Fetch stores
// // @Tags district
// // @Accept application/json
// // @Produce json
// // @Param roleId query string false "roleId"
// // @Param search query string false "search"
// // @Success 200 {object} district.GetDistrictManagersRes
// // @Router /customerAdmin/districts/get-unused-district-managers [get]
// func FetchDistrictManagersInDistrictTab(c *fiber.Ctx) error {
// 	storeColl := database.GetCollection("store")

// 	roleId := c.Query("roleId", "")
// 	// search := c.Query("search", "")

// 	roleObjID, err := primitive.ObjectIDFromHex(roleId)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(district.GetDistrictManagersRes{
// 			Status:  false,
// 			Message: "Invalid ID format",
// 		})
// 	}

// 	filter := bson.M{
// 		"isDeleted": false,
// 		"dealer.id": roleObjID,
// 		"districtId": bson.M{
// 			"$exists": false,
// 		},
// 	}

// 	// if search != "" {
// 	// 	filter["businessName"] = primitive.Regex{Pattern: search, Options: "i"}
// 	// }

// 	cursor, err := storeColl.Find(ctx, filter)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(district.GetDistrictManagersRes{
// 			Status:  false,
// 			Message: "Failed to fetch stores: " + err.Error(),
// 		})
// 	}
// 	defer cursor.Close(ctx)

// 	var stores []entity.VeryNewStoreEntity
// 	if err = cursor.All(ctx, &stores); err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(district.GetDistrictManagersRes{
// 			Status:  false,
// 			Message: "Failed to decode stores: " + err.Error(),
// 		})
// 	}

// 	// var districtManagerIds []primitive.ObjectID
// 	// for _, store := range stores {
// 	// 	if store.DistrictManagers != nil {
// 	// 		districtManagerIds = append(districtManagerIds, *store.DistrictManagers...)
// 	// 	}
// 	// }

// 	var districtManagers []district.DistrictManagersRes
// 	if len(districtManagerIds) > 0 {
// 		cur, err := database.GetCollection("user").Find(ctx, bson.M{"_id": bson.M{"$in": districtManagerIds}})
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(district.GetDistrictManagersRes{
// 				Status:  false,
// 				Message: "Failed to fetch districtManagers: " + err.Error(),
// 			})
// 		}
// 		defer cur.Close(ctx)

// 		var districtManagersData []entity.VeryUserEntity
// 		if err = cur.All(ctx, &districtManagersData); err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(district.GetDistrictManagersRes{
// 				Status:  false,
// 				Message: "Failed to decode districtanagers: " + err.Error(),
// 			})
// 		}

// 		for _, districtManager := range districtManagersData {
// 			firstName := ""
// 			lastName := ""
// 			if districtManager.Role == "districtManager" {
// 				firstName = districtManager.DistrictManager.FirstName
// 				lastName = districtManager.DistrictManager.LastName
// 			}
// 			districtManagers = append(districtManagers, district.DistrictManagersRes{
// 				Id:        districtManager.Id,
// 				FirstName: firstName,
// 				LastName:  lastName,
// 			})
// 		}
// 	}

// 	if len(districtManagers) == 0 {
// 		return c.Status(fiber.StatusOK).JSON(district.GetDistrictManagersRes{
// 			Status:              true,
// 			Message:             "No data found",
// 			DistrictManagersRes: []district.DistrictManagersRes{},
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(district.GetDistrictManagersRes{
// 		Status:              true,
// 		Message:             "data fetched successfully",
// 		DistrictManagersRes: districtManagers,
// 	})
// }
