package dealer

import (
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch dealer listings
// @Description Fetch dealer listings
// @Tags admin
// @Accept application/json
// @Param dealerId query string true "dealerId"
// @Param listingType query string true "listingType"
// @Produce json
// @Success 200 {object} dealer.GetDistrictManagerRes
// @Router /admin/dealers/get-all-listings [get]
func FetchDealerTabListing(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")
	dealerId := c.Query("dealerId", "")
	listingType := c.Query("listingType", "")

	dealerObjId, err := primitive.ObjectIDFromHex(dealerId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Invalid dealer ID format",
		})
	}

	var user entity.VeryUserEntity
	err = userColl.FindOne(ctx, bson.M{"_id": dealerObjId}).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Failed to fetch user: " + err.Error(),
		})
	}

	stores := []primitive.ObjectID{}
	switch user.Role {
	case "dealer":
		if user.Dealer != nil {
			stores = user.Dealer.Stores
		}
	case "masterAgent":
		if user.MasterAgent != nil {
			stores = user.MasterAgent.Stores
		}
	case "districtManager":
		if user.DistrictManager != nil {
			stores = user.DistrictManager.Stores
		}
	case "storeManager":
		if user.StoreManager != nil {
			stores = user.StoreManager.Stores
		}
	case "storeAssistantManager":
		if user.StoreAssistantManager != nil {
			stores = user.StoreAssistantManager.Stores
		}
	case "storeAssociate":
		if user.StoreAssociate != nil {
			stores = user.StoreAssociate.Stores
		}
	case "operation":
		if user.Operation != nil {
			stores = user.Operation.Stores
		}
	default:
		return c.Status(fiber.StatusBadRequest).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Invalid role",
		})
	}

	if len(stores) == 0 {
		return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictManagerRes{
			Status:  true,
			Message: "No stores associated with this roleId",
			DataRes: []dealer.DistrictManagerRes{},
		})
	}

	var filter bson.M
	switch listingType {
	case "districtManager":
		filter = bson.M{"districtManager.stores": bson.M{"$in": stores}, "status.isDeleted": false, "status.registration.registrationRequestStatus": bson.M{
			"$in": []string{"pending", "accepted"},
		}}
	case "storeAssistantManager":
		filter = bson.M{"storeAssistantManager.stores": bson.M{"$in": stores}, "status.isDeleted": false, "status.registration.registrationRequestStatus": bson.M{
			"$in": []string{"pending", "accepted"},
		}}
	case "storeAssociate":
		filter = bson.M{"storeAssociate.stores": bson.M{"$in": stores}, "status.isDeleted": false, "status.registration.registrationRequestStatus": bson.M{
			"$in": []string{"pending", "accepted"},
		}}
	case "operation":
		filter = bson.M{"operation.stores": bson.M{"$in": stores}, "status.isDeleted": false, "status.registration.registrationRequestStatus": bson.M{
			"$in": []string{"pending", "accepted"},
		}}
	case "storeManager":
		filter = bson.M{"storeManager.stores": bson.M{"$in": stores}, "status.isDeleted": false, "status.registration.registrationRequestStatus": bson.M{
			"$in": []string{"pending", "accepted"},
		}}
	default:
		return c.Status(fiber.StatusBadRequest).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Invalid listing type",
		})
	}

	cursor, err := userColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
			Status:  false,
			Message: "Failed to fetch users: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var districtManagers []dealer.DistrictManagerRes
	for cursor.Next(ctx) {
		var districtManager entity.VeryUserEntity
		if err := cursor.Decode(&districtManager); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
				Status:  false,
				Message: "Failed to decode users",
			})
		}

		firstName := ""
		lastName := ""
		dialCode := ""
		number := ""
		firstStoreName := ""
		var storesLenth int64

		switch listingType {
		case "districtManager":
			if districtManager.DistrictManager != nil {
				firstName = districtManager.DistrictManager.FirstName
				lastName = districtManager.DistrictManager.LastName
				dialCode = districtManager.DistrictManager.MobileNumber.DialCode
				number = districtManager.DistrictManager.MobileNumber.Number
				storesLenth = int64(len((districtManager.DistrictManager.Stores)))
				if len(districtManager.DistrictManager.Stores) > 0 {
					firstStoreName = getStoreName(districtManager.DistrictManager.Stores[0])
				}
			}
		case "storeAssistantManager":
			if districtManager.StoreAssistantManager != nil {
				firstName = districtManager.StoreAssistantManager.FirstName
				lastName = districtManager.StoreAssistantManager.LastName
				dialCode = districtManager.StoreAssistantManager.MobileNumber.DialCode
				number = districtManager.StoreAssistantManager.MobileNumber.Number
				storesLenth = int64(len((districtManager.StoreAssistantManager.Stores)))
				if len(districtManager.StoreAssistantManager.Stores) > 0 {
					firstStoreName = getStoreName(districtManager.StoreAssistantManager.Stores[0])
				}
			}
		case "storeAssociate":
			if districtManager.StoreAssociate != nil {
				firstName = districtManager.StoreAssociate.FirstName
				lastName = districtManager.StoreAssociate.LastName
				dialCode = districtManager.StoreAssociate.MobileNumber.DialCode
				number = districtManager.StoreAssociate.MobileNumber.Number
				storesLenth = int64(len((districtManager.StoreAssociate.Stores)))
				if len(districtManager.StoreAssociate.Stores) > 0 {
					firstStoreName = getStoreName(districtManager.StoreAssociate.Stores[0])
				}
			}
		case "operation":
			if districtManager.Operation != nil {
				firstName = districtManager.Operation.FirstName
				lastName = districtManager.Operation.LastName
				dialCode = districtManager.Operation.MobileNumber.DialCode
				number = districtManager.Operation.MobileNumber.Number
				storesLenth = int64(len((districtManager.Operation.Stores)))
				if len(districtManager.Operation.Stores) > 0 {
					firstStoreName = getStoreName(districtManager.Operation.Stores[0])
				}
			}
		case "storeManager":
			if districtManager.StoreManager != nil {
				firstName = districtManager.StoreManager.FirstName
				lastName = districtManager.StoreManager.LastName
				dialCode = districtManager.StoreManager.MobileNumber.DialCode
				number = districtManager.StoreManager.MobileNumber.Number
				storesLenth = int64(len((districtManager.StoreManager.Stores)))
				if len(districtManager.StoreManager.Stores) > 0 {
					firstStoreName = getStoreName(districtManager.StoreManager.Stores[0])
				}
			}
		}

		registrationRequestStatus := ""
		if districtManager.Status.Registration.RegistrationRequestStatus != nil {
			registrationRequestStatus = *districtManager.Status.Registration.RegistrationRequestStatus
		}

		districtManagers = append(districtManagers, dealer.DistrictManagerRes{
			Id:        districtManager.Id,
			FirstName: firstName,
			LastName:  lastName,
			Email:     districtManager.Login.Email,
			MobileNumber: dealer.MobileNumber{
				DialCode: dialCode,
				Number:   number,
			},
			FirstStoreName: firstStoreName,
			NumbOfStores:   storesLenth,
			IsRegistered:   districtManager.Status.Registration.IsRegistered,
			Status:         registrationRequestStatus,
		})
	}

	if len(districtManagers) == 0 {
		return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictManagerRes{
			Status:  true,
			Message: "No data found",
			DataRes: []dealer.DistrictManagerRes{},
		})
	}

	return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictManagerRes{
		Status:  true,
		Message: "Users fetched successfully",
		DataRes: districtManagers,
	})
}

func getStoreName(storeID primitive.ObjectID) string {
	var store entity.VeryNewStoreEntity
	err := database.GetCollection("store").FindOne(ctx, bson.M{"_id": storeID}).Decode(&store)
	if err != nil {
		return ""
	}
	return store.BusinessName
}
