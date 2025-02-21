package commonApis

import (
	"tbvAssistant/database"
	commonApis "tbvAssistant/dto/admin/commonApis"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch stores
// @Description Fetch stores
// @Tags commonApis
// @Accept application/json
// @Produce json
// @Param roleId query string false "roleId"
// @Param role query string false "role"
// @Param search query string false "search"
// @Success 200 {object} commonApis.GetStoresRes
// @Router /customerAdmin/common/get-unused-stores [get]
func FetchStoresBasedOnRole(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")
	storeColl := database.GetCollection("store")

	roleId := c.Query("roleId", "")
	search := c.Query("search", "")

	roleObjID, err := primitive.ObjectIDFromHex(roleId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.GetStoresRes{
			Status:  false,
			Message: "Invalid roleId format",
		})
	}

	var user entity.VeryUserEntity
	err = userColl.FindOne(ctx, bson.M{"_id": roleObjID}).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetStoresRes{
			Status:  false,
			Message: "User not found: " + err.Error(),
		})
	}

	var storeIDs []primitive.ObjectID
	if user.Dealer != nil {
		storeIDs = user.Dealer.Stores
	} else if user.MasterAgent != nil {
		storeIDs = user.MasterAgent.Stores
	} else if user.StoreManager != nil {
		storeIDs = user.StoreManager.Stores
	} else if user.StoreAssistantManager != nil {
		storeIDs = user.StoreAssistantManager.Stores
	} else if user.StoreAssociate != nil {
		storeIDs = user.StoreAssociate.Stores
	} else if user.Operation != nil {
		storeIDs = user.Operation.Stores
	}

	if len(storeIDs) == 0 {
		return c.Status(fiber.StatusOK).JSON(commonApis.GetStoresRes{
			Status:    true,
			Message:   "No stores associated with this user",
			StoresRes: []commonApis.StoresRes{},
		})
	}

	filter := bson.M{
		"_id": bson.M{"$in": storeIDs},
	}

	if search != "" {
		filter["businessName"] = bson.M{"$regex": search, "$options": "i"}
	}

	cursor, err := storeColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetStoresRes{
			Status:  false,
			Message: "Failed to fetch stores: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var storesData []commonApis.StoresRes
	for cursor.Next(ctx) {
		var store entity.VeryNewStoreEntity
		if err := cursor.Decode(&store); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetStoresRes{
				Status:  false,
				Message: "Failed to decode store data",
			})
		}
		storesData = append(storesData, commonApis.StoresRes{
			Id:   store.Id,
			Name: store.BusinessName,
		})
	}

	if len(storesData) == 0 {
		return c.Status(fiber.StatusOK).JSON(commonApis.GetStoresRes{
			Status:    true,
			Message:   "No Data Found",
			StoresRes: []commonApis.StoresRes{},
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.GetStoresRes{
		Status:    true,
		Message:   "Data fetched successfully",
		StoresRes: storesData,
	})
}
