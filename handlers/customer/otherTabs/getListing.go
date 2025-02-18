package otherTabs

// import (
// 	"context"
// 	"tbvAssistant/database"
// 	"tbvAssistant/dto/admin/commonApis"
// 	"tbvAssistant/entity"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// var ctx = context.Background()

// // @Summary Fetch listings
// // @Description Fetch listings
// // @Tags customer
// // @Accept application/json
// // @Param roleId query string true "roleId"
// // @Param role query string true "role"
// // @Param listingType query string true "listingType"
// // @Produce json
// // @Success 200 {object} commonApis.GetTabListingRes
// // @Router /admin/dealer/get-all-listings [get]
// func FetchTabListing(c *fiber.Ctx) error {
// 	userColl := database.GetCollection("user")
// 	roleId := c.Query("roleId", "")
// 	role := c.Query("role", "")
// 	listingType := c.Query("listingType", "")

// 	roleObjId, err := primitive.ObjectIDFromHex(roleId)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(commonApis.GetTabListingRes{
// 			Status:  false,
// 			Message: "Invalid dealer ID format",
// 		})
// 	}

// 	filter := bson.M{
// 		"isDeleted": false,
// 	}

// 	switch role {
// 	case "dealer":
// 		filter["dealer.id"] = roleObjId
// 	case "masterAgent":
// 		filter["masterAgent.id"] = roleObjId
// 	case "districtManager":
// 		filter["districtManagers"] = roleObjId
// 	case "storeManager":
// 		filter["storeManagers"] = roleObjId
// 	case "storeAssistantManager":
// 		filter["storeAssistantManagers"] = roleObjId
// 	case "storeAssosicate":
// 		filter["storeAssosicates"] = roleObjId
// 	case "operation":
// 		filter["operations"] = roleObjId
// 	default:
// 		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabListingRes{
// 			Status:  false,
// 			Message: "Invalid Role",
// 		})
// 	}

// 	cursor, err := database.GetCollection("store").Find(ctx, filter)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabListingRes{
// 			Status:  false,
// 			Message: "Failed to fetch stores: " + err.Error(),
// 		})
// 	}
// 	defer cursor.Close(ctx)

// 	var stores []entity.VeryNewStoreEntity
// 	if err = cursor.All(ctx, &stores); err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabListingRes{
// 			Status:  false,
// 			Message: "Failed to decode stores: " + err.Error(),
// 		})
// 	}

// 	userStoreMap := make(map[primitive.ObjectID]struct {
// 		Count      int64
// 		FirstStore string
// 	})

// 	var userIds []primitive.ObjectID
// 	for _, store := range stores {
// 		var userList *[]primitive.ObjectID

// 		switch listingType {
// 		case "districtManager":
// 			userList = store.DistrictManagers
// 		case "storeManager":
// 			userList = store.StoreManagers
// 		case "storeAssistantManager":
// 			userList = store.StoreAssistantManagers
// 		case "storeAssociate":
// 			userList = store.StoreAssociates
// 		case "operation":
// 			userList = store.Operations
// 		}

// 		if userList != nil {
// 			for _, userId := range *userList {
// 				userIds = append(userIds, userId)

// 				if data, exists := userStoreMap[userId]; exists {
// 					data.Count++
// 					userStoreMap[userId] = data
// 				} else {
// 					userStoreMap[userId] = struct {
// 						Count      int64
// 						FirstStore string
// 					}{
// 						Count:      1,
// 						FirstStore: store.BusinessName,
// 					}
// 				}

// 			}
// 		}
// 	}

// 	var usersRes []commonApis.TabListingRes
// 	if len(userIds) > 0 {
// 		cursor, err = userColl.Find(ctx, bson.M{"_id": bson.M{"$in": userIds}})
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabListingRes{
// 				Status:  false,
// 				Message: "Failed to fetch user data: " + err.Error(),
// 			})
// 		}
// 		defer cursor.Close(ctx)

// 		var users []entity.VeryUserEntity
// 		if err := cursor.All(ctx, &users); err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabListingRes{
// 				Status:  false,
// 				Message: "Failed to decode user data: " + err.Error(),
// 			})
// 		}

// 		for _, user := range users {
// 			storeData := userStoreMap[user.Id]
// 			firstName := ""
// 			lastName := ""
// 			email := ""
// 			dialCode := ""
// 			number := ""
// 			switch user.Role {
// 			case "storeManager":
// 				firstName = user.StoreManager.FirstName
// 				lastName = user.StoreManager.LastName
// 				email = user.Login.Email
// 				dialCode = user.StoreManager.MobileNumber.DialCode
// 				number = user.StoreManager.MobileNumber.Number
// 			case "storeAssistantManager":
// 				firstName = user.StoreAssistantManager.FirstName
// 				lastName = user.StoreAssistantManager.LastName
// 				email = user.Login.Email
// 				dialCode = user.StoreAssistantManager.MobileNumber.DialCode
// 				number = user.StoreAssistantManager.MobileNumber.Number
// 			case "storeAssociate":
// 				firstName = user.StoreAssociate.FirstName
// 				lastName = user.StoreAssociate.LastName
// 				email = user.Login.Email
// 				dialCode = user.StoreAssociate.MobileNumber.DialCode
// 				number = user.StoreAssociate.MobileNumber.Number
// 			case "districtManager":
// 				firstName = user.DistrictManager.FirstName
// 				lastName = user.DistrictManager.LastName
// 				email = user.Login.Email
// 				dialCode = user.DistrictManager.MobileNumber.DialCode
// 				number = user.DistrictManager.MobileNumber.Number
// 			case "operations":
// 				firstName = user.Operation.FirstName
// 				lastName = user.Operation.LastName
// 				email = user.Login.Email
// 				dialCode = user.Operation.MobileNumber.DialCode
// 				number = user.Operation.MobileNumber.Number
// 			default:
// 				return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabListingRes{
// 					Status:  false,
// 					Message: "Invalid Role",
// 				})
// 			}
// 			usersRes = append(usersRes, commonApis.TabListingRes{
// 				Id:        user.Id,
// 				FirstName: firstName,
// 				LastName:  lastName,
// 				Email:     email,
// 				MobileNumber: commonApis.MobileNumber{
// 					DialCode: dialCode,
// 					Number:   number,
// 				},
// 				FirstStoreName: storeData.FirstStore,
// 				NumbOfStores:   storeData.Count,
// 			})
// 		}
// 	}

// 	if len(usersRes) == 0 {
// 		return c.Status(fiber.StatusOK).JSON(commonApis.GetTabListingRes{
// 			Status:  true,
// 			Message: "No data found",
// 			DataRes: []commonApis.TabListingRes{},
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(commonApis.GetTabListingRes{
// 		Status:  true,
// 		Message: "Users fetched successfully",
// 		DataRes: usersRes,
// 	})
// }
