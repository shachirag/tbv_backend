// package commonApis

package commonApis

import (
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch store listings
// @Description Fetch store listings
// @Tags commonApis
// @Accept application/json
// @Param storeId query string true "storeId"
// @Param listingType query string true "listingType"
// @Produce json
// @Success 200 {object} dealer.GetDistrictManagerRes
// @Router /customerAdmin/common/get-store-listings [get]
func FetchStoreTabListing(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")
	storeId := c.Query("storeId", "")
	listingType := c.Query("listingType", "")

	storeObjId, err := primitive.ObjectIDFromHex(storeId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Invalid store ID format",
		})
	}

	filter := bson.M{}
	switch listingType {
	case "districtManager":
		filter = bson.M{
			"role":                   "districtManager",
			"status.isDeleted":       false,
			"status.isBlocked":       false,
			"districtManager.stores": storeObjId,
			"status.registration.registrationRequestStatus": bson.M{
				"$in": []string{"pending", "accepted"},
			},
		}
	case "storeManager":
		filter = bson.M{
			"role":                "storeManager",
			"status.isDeleted":    false,
			"status.isBlocked":    false,
			"storeManager.stores": storeObjId,
			"status.registration.registrationRequestStatus": bson.M{
				"$in": []string{"pending", "accepted"},
			},
		}
	case "storeAssistantManager":
		filter = bson.M{
			"role":                         "storeAssistantManager",
			"status.isDeleted":             false,
			"status.isBlocked":             false,
			"storeAssistantManager.stores": storeObjId,
			"status.registration.registrationRequestStatus": bson.M{
				"$in": []string{"pending", "accepted"},
			},
		}
	case "storeAssociate":
		filter = bson.M{
			"role":                  "storeAssociate",
			"status.isDeleted":      false,
			"status.isBlocked":      false,
			"storeAssociate.stores": storeObjId,
			"status.registration.registrationRequestStatus": bson.M{
				"$in": []string{"pending", "accepted"},
			},
		}
	case "operation":
		filter = bson.M{
			"role":             "operation",
			"status.isDeleted": false,
			"status.isBlocked": false,
			"operation.stores": storeObjId,
			"status.registration.registrationRequestStatus": bson.M{
				"$in": []string{"pending", "accepted"},
			},
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Invalid Role",
		})
	}

	var userData []entity.VeryUserEntity
	cursor, err := userColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Failed to fetch users",
		})
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &userData); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Failed to parse user data",
		})
	}

	if len(userData) == 0 {
		return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictManagerRes{
			Status:  true,
			Message: "No data found",
			DataRes: []dealer.DistrictManagerRes{},
		})
	}

	storeIds := []primitive.ObjectID{}
	for _, user := range userData {
		switch listingType {
		case "districtManager":
			if len(user.DistrictManager.Stores) > 0 {
				storeIds = append(storeIds, user.DistrictManager.Stores[0])
			}
		case "storeManager":
			if len(user.StoreManager.Stores) > 0 {
				storeIds = append(storeIds, user.StoreManager.Stores[0])
			}
		case "storeAssistantManager":
			if len(user.StoreAssistantManager.Stores) > 0 {
				storeIds = append(storeIds, user.StoreAssistantManager.Stores[0])
			}
		case "storeAssociate":
			if len(user.StoreAssociate.Stores) > 0 {
				storeIds = append(storeIds, user.StoreAssociate.Stores[0])
			}
		case "operation":
			if len(user.Operation.Stores) > 0 {
				storeIds = append(storeIds, user.Operation.Stores[0])
			}
		}
	}

	storeNameMap := make(map[primitive.ObjectID]string)
	if len(storeIds) > 0 {
		storeFilter := bson.M{"_id": bson.M{"$in": storeIds}}
		var storeData []entity.VeryNewStoreEntity
		storeCursor, err := database.GetCollection("store").Find(ctx, storeFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to fetch store details",
			})
		}
		defer storeCursor.Close(ctx)

		if err := storeCursor.All(ctx, &storeData); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to parse store data",
			})
		}

		for _, store := range storeData {
			storeNameMap[store.Id] = store.BusinessName
		}
	}

	firstName := ""
	lastName := ""
	email := ""
	dialCode := ""
	number := ""
	var storesCount int64
	firstStoreName := ""
	var userRes []dealer.DistrictManagerRes
	for _, userResponse := range userData {
		switch listingType {
		case "districtManager":
			firstName = userResponse.DistrictManager.FirstName
			lastName = userResponse.DistrictManager.LastName
			email = userResponse.Login.Email
			dialCode = userResponse.DistrictManager.MobileNumber.DialCode
			number = userResponse.DistrictManager.MobileNumber.Number
			storesCount = int64(len(userResponse.DistrictManager.Stores))
			if len(userResponse.DistrictManager.Stores) > 0 {
				firstStoreName = storeNameMap[userResponse.DistrictManager.Stores[0]]
			}
		case "storeManager":
			firstName = userResponse.StoreManager.FirstName
			lastName = userResponse.StoreManager.LastName
			email = userResponse.Login.Email
			dialCode = userResponse.StoreManager.MobileNumber.DialCode
			number = userResponse.StoreManager.MobileNumber.Number
			storesCount = int64(len(userResponse.StoreManager.Stores))
			if len(userResponse.StoreManager.Stores) > 0 {
				firstStoreName = storeNameMap[userResponse.StoreManager.Stores[0]]
			}
		case "storeAssistantManager":
			firstName = userResponse.StoreAssistantManager.FirstName
			lastName = userResponse.StoreAssistantManager.LastName
			email = userResponse.Login.Email
			dialCode = userResponse.StoreAssistantManager.MobileNumber.DialCode
			number = userResponse.StoreAssistantManager.MobileNumber.Number
			storesCount = int64(len(userResponse.StoreAssistantManager.Stores))
			if len(userResponse.StoreAssistantManager.Stores) > 0 {
				firstStoreName = storeNameMap[userResponse.StoreAssistantManager.Stores[0]]
			}
		case "storeAssociate":
			firstName = userResponse.StoreAssociate.FirstName
			lastName = userResponse.StoreAssociate.LastName
			email = userResponse.Login.Email
			dialCode = userResponse.StoreAssociate.MobileNumber.DialCode
			number = userResponse.StoreAssociate.MobileNumber.Number
			storesCount = int64(len(userResponse.StoreAssociate.Stores))
			if len(userResponse.StoreAssociate.Stores) > 0 {
				firstStoreName = storeNameMap[userResponse.StoreAssociate.Stores[0]]
			}
		case "operation":
			firstName = userResponse.Operation.FirstName
			lastName = userResponse.Operation.LastName
			email = userResponse.Login.Email
			dialCode = userResponse.Operation.MobileNumber.DialCode
			number = userResponse.Operation.MobileNumber.Number
			storesCount = int64(len(userResponse.Operation.Stores))
			if len(userResponse.Operation.Stores) > 0 {
				firstStoreName = storeNameMap[userResponse.Operation.Stores[0]]
			}
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Invalid Role",
			})
		}

		registrationRequestStatus := ""
		if userResponse.Status.Registration.RegistrationRequestStatus != nil {
			registrationRequestStatus = *userResponse.Status.Registration.RegistrationRequestStatus
		}

		userRes = append(userRes, dealer.DistrictManagerRes{
			Id:        userResponse.Id,
			FirstName: firstName,
			LastName:  lastName,
			Email:     email,
			MobileNumber: dealer.MobileNumber{
				DialCode: dialCode,
				Number:   number,
			},
			NumbOfStores:   storesCount,
			FirstStoreName: firstStoreName,
			IsRegistered:   userResponse.Status.Registration.IsRegistered,
			Status:         registrationRequestStatus,
		})
	}

	return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictManagerRes{
		Status:  true,
		Message: "Users fetched successfully",
		DataRes: userRes,
	})
}
