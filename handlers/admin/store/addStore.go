package storeHandlers

import (
	"strings"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary add store
// @Description add store
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
//
// @Param admin body store.AddStoreReqDto true "add store"
// @Produce json
// @Success 200 {object} store.AddStoreResDto
// @Router /admin/stores/add-store [post]
func AddStore(c *fiber.Ctx) error {
	var (
		storeColl = database.GetCollection("store")
		userColl  = database.GetCollection("user")
		data      store.AddStoreReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{"tspId": data.TspId}
	exists, err := storeColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}
	if exists > 0 {
		return c.Status(400).JSON(store.AddStoreResDto{
			Status:  false,
			Message: "store with this tspId already exists.",
		})
	}

	var users []entity.VeryUserEntity
	cursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": []primitive.ObjectID{data.DealerId, data.MasterAgentId}}})
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: "Failed to fetch user data: " + err.Error(),
		})
	}
	if err = cursor.All(ctx, &users); err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: "Failed to decode user data: " + err.Error(),
		})
	}

	var dealerData, masterAgentData entity.VeryUserEntity
	for _, user := range users {
		if user.Id == data.DealerId {
			dealerData = user
		} else if user.Id == data.MasterAgentId {
			masterAgentData = user
		}
	}

	if dealerData.Id.IsZero() {
		return c.Status(fiber.StatusNotFound).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "Dealer not found",
		})
	}
	if masterAgentData.Id.IsZero() {
		return c.Status(fiber.StatusNotFound).JSON(store.StoreDetailResDto{
			Status:  false,
			Message: "MasterAgent not found",
		})
	}

	dealerFirstName, dealerLastName := "", ""
	if dealerData.Dealer != nil {
		dealerFirstName = dealerData.Dealer.FirstName
		dealerLastName = dealerData.Dealer.LastName
	}

	masterAgentFirstName, masterAgentLastName := "", ""
	if masterAgentData.MasterAgent != nil {
		masterAgentFirstName = masterAgentData.MasterAgent.FirstName
		masterAgentLastName = masterAgentData.MasterAgent.LastName
	}

	storeData := entity.VeryNewStoreEntity{
		Id:                  primitive.NewObjectID(),
		StoreWhatsAppNumber: data.WhatsApp,
		Dealer: entity.VeryDealerStoreEntity{
			Id:        data.DealerId,
			FirstName: dealerFirstName,
			LastName:  dealerLastName,
		},
		MasterAgent: entity.VeryMasterAgentStoreEntity{
			Id:        data.MasterAgentId,
			FirstName: masterAgentFirstName,
			LastName:  masterAgentLastName,
		},
		IsDeleted:        false,
		DbaName:          data.DbaName,
		StorePhoneNumber: data.ContactNumber,
		StoreAddress: entity.Address{
			MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
			ZipCode:           data.BusinessAddress.ZipCode,
			State:             data.BusinessAddress.State,
			City:              data.BusinessAddress.City,
			Address:           data.BusinessAddress.Address,
		},
		BusinessName: data.BusinessName,
		StoreEmail:   strings.ToLower(data.Email),
		TspId:        data.TspId,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	_, err = storeColl.InsertOne(ctx, storeData)
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: "Failed to insert store data: " + err.Error(),
		})
	}

	return c.Status(200).JSON(store.AddStoreResDto{
		Status:  true,
		Message: "Store added successfully.",
	})
}
