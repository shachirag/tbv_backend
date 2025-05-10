package dealer

import (
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch inbox detail
// @Description Fetch inbox detail
// @Tags admin
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Param id query string true "id"
// @Produce json
// @Success 200 {object} dealer.DealerDetailResDto
// @Router /admin/dealer/get-dealer-detail [get]
func FetchDealerById(c *fiber.Ctx) error {
	id := c.Query("id", "")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.DealerDetailResDto{
			Status:  false,
			Message: "id is mandatory",
		})
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.DealerDetailResDto{
			Status:  false,
			Message: "Invalid ID format",
		})
	}

	var dealerData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": objID}).Decode(&dealerData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(dealer.DealerDetailResDto{
				Status:  false,
				Message: "Dealer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.DealerDetailResDto{
			Status:  false,
			Message: "Failed to fetch dealer data: " + err.Error(),
		})
	}

	address := &dealer.Address{
		MainOfficeAddress: dealerData.Dealer.Address.MainOfficeAddress,
		City:              dealerData.Dealer.Address.City,
		ShortState:        dealerData.Dealer.Address.ShortState,
		State:             dealerData.Dealer.Address.State,
		Address:           dealerData.Dealer.Address.Address,
		ZipCode:           dealerData.Dealer.Address.ZipCode,
	}

	dealerStoreIds := []primitive.ObjectID{}
	if dealerData.Dealer != nil {
		dealerStoreIds = dealerData.Dealer.Stores
	}

	storeDetails, err := fetchStoresByIds(dealerData.Id, dealerStoreIds)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.DealerDetailResDto{
			Status:  false,
			Message: "Failed to fetch store details: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(dealer.DealerDetailResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		DealerDetailRes: dealer.DealerDetailRes{
			Id:        dealerData.Id,
			FirstName: dealerData.Dealer.FirstName,
			LastName:  dealerData.Dealer.LastName,
			Email:     dealerData.Login.Email,
			MobileNumber: dealer.MobileNumber{
				DialCode: dealerData.Dealer.MobileNumber.DialCode,
				Number:   dealerData.Dealer.MobileNumber.Number,
			},
			IsRegistered: dealerData.Status.Registration.IsRegistered,
			PinNumber:    dealerData.Dealer.PinNumber,
			Address:      address,
			Stores:       storeDetails,
		},
	})
}

func fetchStoresByIds(dealerId primitive.ObjectID, dealerStoreIds []primitive.ObjectID) ([]dealer.Stores, error) {
	storeColl := database.GetCollection("store")
	userColl := database.GetCollection("user")
	if len(dealerStoreIds) == 0 {
		return []dealer.Stores{}, nil
	}
	cursor, err := storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": dealerStoreIds}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var stores []entity.VeryNewStoreEntity
	if err := cursor.All(ctx, &stores); err != nil {
		return nil, err
	}

	var dealerData entity.VeryUserEntity
	err = userColl.FindOne(ctx, bson.M{"_id": dealerId}).Decode(&dealerData)
	if err != nil {
		return nil, err
	}

	dealerFirstname := ""
	dealerLastname := ""
	if dealerData.Dealer != nil {
		dealerFirstname = dealerData.Dealer.FirstName
		dealerLastname = dealerData.Dealer.LastName
	}

	dealerInfo := dealer.Dealer{
		Id:           dealerData.Id,
		Din:          dealerData.Din,
		FirstName:    dealerFirstname,
		LastName:     dealerLastname,
		IsRegistered: dealerData.Status.Registration.IsRegistered,
	}

	var masterAgentIDs []primitive.ObjectID
	masterAgentIDMap := make(map[primitive.ObjectID]bool)

	for _, store := range stores {
		if !store.MasterAgent.Id.IsZero() && !masterAgentIDMap[store.MasterAgent.Id] {
			masterAgentIDs = append(masterAgentIDs, store.MasterAgent.Id)
			masterAgentIDMap[store.MasterAgent.Id] = true
		}
	}

	masterAgents := make(map[primitive.ObjectID]dealer.MasterAgent)
	if len(masterAgentIDs) > 0 {
		var masterAgentEntities []entity.VeryUserEntity
		cursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": masterAgentIDs}})
		if err != nil {
			return nil, err
		}
		defer cursor.Close(ctx)

		if err := cursor.All(ctx, &masterAgentEntities); err != nil {
			return nil, err
		}

		for _, masterAgent := range masterAgentEntities {
			masterAgentFirstname := ""
			masterAgentLastname := ""
			if masterAgent.MasterAgent != nil {
				masterAgentFirstname = masterAgent.MasterAgent.FirstName
				masterAgentLastname = masterAgent.MasterAgent.LastName
			}
			masterAgents[masterAgent.Id] = dealer.MasterAgent{
				Id:           masterAgent.Id,
				FirstName:    masterAgentFirstname,
				LastName:     masterAgentLastname,
				IsRegistered: masterAgent.Status.Registration.IsRegistered,
			}
		}
	}

	var dealerStores []dealer.Stores
	for _, store := range stores {
		masterAgentData, exists := masterAgents[store.MasterAgent.Id]
		if !exists {
			// If master agent data is not found, return default empty values
			masterAgentData = dealer.MasterAgent{
				Id:           primitive.NilObjectID,
				FirstName:    "",
				LastName:     "",
				IsRegistered: false,
			}
		}

		dealerStores = append(dealerStores, dealer.Stores{
			Id:           store.Id,
			BusinessName: store.BusinessName,
			TspId:        store.TspId,
			Email:        store.StoreEmail,
			Dealer:       dealerInfo,
			MasterAgent:  masterAgentData,
		})
	}

	return dealerStores, nil
}
