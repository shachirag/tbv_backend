package commonApis

import (
	"tbvAssistant/database"
	store "tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch store detail
// @Description Fetch store detail
// @Tags commonApis
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Param storeId query string true "storeId"
// @Param role query string true "role"
// @Produce json
// @Success 200 {object} store.StoreDetailResDto
// @Router /customerAdmin/common/get-store-detail [get]
func FetchStoreById(c *fiber.Ctx) error {
	role := c.Query("role", "")
	storeId := c.Query("storeId", "")
	if storeId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "storeId is mandatory",
		})
	}

	storeObjId, err := primitive.ObjectIDFromHex(storeId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "Invalid storeId format",
		})
	}

	var storeData entity.VeryNewStoreEntity
	storeColl := database.GetCollection("store")
	err = storeColl.FindOne(ctx, bson.M{"_id": storeObjId}).Decode(&storeData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(store.StoreDetailResDto{
				Status:  false,
				Message: "store not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "Failed to fetch store data: " + err.Error(),
		})
	}

	var masterAgentData entity.VeryUserEntity
	masterAgentColl := database.GetCollection("user")
	err = masterAgentColl.FindOne(ctx, bson.M{"_id": storeData.MasterAgent.Id}).Decode(&masterAgentData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(store.StoreDetailResDto{
				Status:  false,
				Message: "masterAgent not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "Failed to fetch masterAgent data: " + err.Error(),
		})
	}

	var dealerData entity.VeryUserEntity
	dealerColl := database.GetCollection("user")
	err = dealerColl.FindOne(ctx, bson.M{"_id": storeData.Dealer.Id}).Decode(&dealerData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(store.StoreDetailResDto{
				Status:  false,
				Message: "dealer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "Failed to fetch dealer data: " + err.Error(),
		})
	}

	listings := []store.Listing{}
	roleListings := map[string]struct {
		roles    []string
		isAdd    bool
		isEdit   bool
		isDelete bool
	}{
		"masterAgent": {
			roles:    []string{"District Managers", "Store Managers", "Store Assistant Managers", "Store Associates", "Operations"},
			isAdd:    false,
			isEdit:   false,
			isDelete: false,
		},
		"masterAgentRepresentative": {
			roles:    []string{"District Managers", "Store Managers", "Store Assistant Managers", "Store Associates", "Operations"},
			isAdd:    false,
			isEdit:   false,
			isDelete: false,
		},
		"admin": {
			roles:    []string{"District Managers", "Store Managers", "Store Assistant Managers", "Store Associates", "Operations"},
			isAdd:    true,
			isEdit:   true,
			isDelete: true,
		},
		"dealer": {
			roles:    []string{"District Managers", "Store Managers", "Store Assistant Managers", "Store Associates", "Operations"},
			isAdd:    true,
			isEdit:   true,
			isDelete: true,
		},
		"districtManager": {
			roles:    []string{"Store Managers", "Store Assistant Managers", "Store Associates", "Operations"},
			isAdd:    true,
			isEdit:   true,
			isDelete: true,
		},
		"storeManager": {
			roles:    []string{"Store Assistant Managers", "Store Associates", "Operations"},
			isAdd:    true,
			isEdit:   true,
			isDelete: true,
		},
		"storeAssistantManager": {
			roles:    []string{"Store Associates", "Operations"},
			isAdd:    true,
			isEdit:   true,
			isDelete: true,
		},
		"storeAssociate": {
			roles:    []string{"Operations"},
			isAdd:    true,
			isEdit:   true,
			isDelete: true,
		},
		"operation": {
			roles:    []string{""},
			isAdd:    false,
			isEdit:   false,
			isDelete: false,
		},
	}

	allowedRoles, exists := roleListings[role]
	if !exists {
		return c.Status(fiber.StatusInternalServerError).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "Invalid Role",
		})
	}

	for _, r := range allowedRoles.roles {
		listings = append(listings, store.Listing{
			Name:     r,
			IsAdd:    allowedRoles.isAdd,
			IsEdit:   allowedRoles.isEdit,
			IsDelete: allowedRoles.isDelete,
		})
	}

	return c.Status(fiber.StatusOK).JSON(store.StoreDetailResDto{
		Status:  true,
		Message: "Store data retrieved successfully",
		StoreDetailRes: store.StoreDetailRes{
			Id:               storeData.Id,
			BusinessName:     storeData.BusinessName,
			Dba:              storeData.DbaName,
			StorePhoneNumber: storeData.StorePhoneNumber,
			Whatsapp:         storeData.StoreWhatsAppNumber,
			TspId:            storeData.TspId,
			Email:            storeData.StoreEmail,
			Address: store.Address{
				MainOfficeAddress: storeData.StoreAddress.MainOfficeAddress,
				City:              storeData.StoreAddress.City,
				State:             storeData.StoreAddress.State,
				Address:           storeData.StoreAddress.Address,
				ZipCode:           storeData.StoreAddress.ZipCode,
			},
			Dealer: store.Dealer{
				Id:           storeData.Dealer.Id,
				FirstName:    dealerData.Dealer.FirstName,
				LastName:     dealerData.Dealer.LastName,
				IsRegistered: dealerData.Status.Registration.IsRegistered,
			},
			MasterAgent: store.MasterAgent{
				Id:           storeData.MasterAgent.Id,
				FirstName:    masterAgentData.MasterAgent.FirstName,
				LastName:     masterAgentData.MasterAgent.LastName,
				IsRegistered: masterAgentData.Status.Registration.IsRegistered,
			},
			Listing: &listings,
		},
	})
}
