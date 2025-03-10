package masterAgent

import (
	"tbvAssistant/database"
	masterAgent "tbvAssistant/dto/admin/masterAgent"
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
// @Success 200 {object} masterAgent.MasterAgentDetailResDto
// @Router /admin/masterAgents/get-masterAgent-detail [get]
func FetchMasterAgentById(c *fiber.Ctx) error {
	id := c.Query("id", "")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(masterAgent.MasterAgentDetailResDto{
			Status:  false,
			Message: "id is mandatory",
		})
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(masterAgent.MasterAgentDetailResDto{
			Status:  false,
			Message: "Invalid ID format",
		})
	}

	var masterAgentData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": objID}).Decode(&masterAgentData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(masterAgent.MasterAgentDetailResDto{
				Status:  false,
				Message: "masterAgent not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.MasterAgentDetailResDto{
			Status:  false,
			Message: "Failed to fetch masterAgent data: " + err.Error(),
		})
	}

	var masterAgentRepsData []entity.VeryUserEntity
	masterAgentRepresentativeFilter := bson.M{
		"masterAgentRepresentative.masterAgentId": objID,
		"status.isDeleted":                        false,
		"status.isBlocked":                        false,
		"status.registration.registrationRequestStatus": bson.M{
			"$in": []string{"pending", "accepted"},
		},
	}

	cur, err := database.GetCollection("user").Find(ctx, masterAgentRepresentativeFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.MasterAgentDetailResDto{
			Status:  false,
			Message: "Failed to fetch master agent representatives: " + err.Error(),
		})
	}
	defer cur.Close(ctx)

	err = cur.All(ctx, &masterAgentRepsData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.MasterAgentDetailResDto{
			Status:  false,
			Message: "Failed to decode master agent representatives: " + err.Error(),
		})
	}

	var masterAgentReps []masterAgent.MasterAgentRep
	for _, masterAgentRep := range masterAgentRepsData {
		firstName := ""
		lastName := ""
		dialCode := ""
		number := ""
		position := ""
		if masterAgentRep.MasterAgentRepresentative != nil {
			firstName = masterAgentRep.MasterAgentRepresentative.FirstName
			lastName = masterAgentRep.MasterAgentRepresentative.LastName
			dialCode = masterAgentRep.MasterAgentRepresentative.MobileNumber.DialCode
			number = masterAgentRep.MasterAgentRepresentative.MobileNumber.Number
			position = masterAgentRep.MasterAgentRepresentative.Position
		}
		masterAgentReps = append(masterAgentReps, masterAgent.MasterAgentRep{
			Id:           masterAgentRep.Id,
			RepName:      firstName + " " + lastName,
			RepMobile:    dialCode + " " + number,
			RepPosition:  position,
			Email:        masterAgentRep.Login.Email,
			IsRegistered: masterAgentRep.Status.Registration.IsRegistered,
		})

	}

	address := &masterAgent.Address{
		MainOfficeAddress: masterAgentData.MasterAgent.Address.MainOfficeAddress,
		City:              masterAgentData.MasterAgent.Address.City,
		State:             masterAgentData.MasterAgent.Address.State,
		Address:           masterAgentData.MasterAgent.Address.Address,
		ZipCode:           masterAgentData.MasterAgent.Address.ZipCode,
	}

	masterAgentStoreIds := []primitive.ObjectID{}
	if masterAgentData.MasterAgent != nil {
		masterAgentStoreIds = masterAgentData.MasterAgent.Stores
	}

	storeDetails, err := fetchStoresByIds(masterAgentData.Id, masterAgentStoreIds)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.MasterAgentDetailResDto{
			Status:  false,
			Message: "Failed to fetch store details: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(masterAgent.MasterAgentDetailResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		MasterAgentDetailRes: masterAgent.MasterAgentDetailRes{
			Id:        masterAgentData.Id,
			FirstName: masterAgentData.MasterAgent.FirstName,
			LastName:  masterAgentData.MasterAgent.LastName,
			Email:     masterAgentData.Login.Email,
			MobileNumber: masterAgent.MobileNumber{
				DialCode: masterAgentData.MasterAgent.MobileNumber.DialCode,
				Number:   masterAgentData.MasterAgent.MobileNumber.Number,
			},
			LandLine:       masterAgentData.MasterAgent.Landline,
			MasterAgentRep: &masterAgentReps,
			IsRegistered:   masterAgentData.Status.Registration.IsRegistered,
			PinNumber:      masterAgentData.MasterAgent.PinNumber,
			Address:        address,
			Stores:         storeDetails,
		},
	})
}

func fetchStoresByIds(masterAgentId primitive.ObjectID, masterAgentStoreIds []primitive.ObjectID) ([]masterAgent.Stores, error) {
	storeColl := database.GetCollection("store")
	userColl := database.GetCollection("user")
	if len(masterAgentStoreIds) == 0 {
		return []masterAgent.Stores{}, nil
	}
	cursor, err := storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": masterAgentStoreIds}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var stores []entity.VeryNewStoreEntity
	if err := cursor.All(ctx, &stores); err != nil {
		return nil, err
	}

	var dealerIDs []primitive.ObjectID
	dealerIDMap := make(map[primitive.ObjectID]bool)

	for _, store := range stores {
		if !store.Dealer.Id.IsZero() && !dealerIDMap[store.Dealer.Id] {
			dealerIDs = append(dealerIDs, store.Dealer.Id)
			dealerIDMap[store.Dealer.Id] = true
		}

	}

	dealers := make(map[primitive.ObjectID]masterAgent.Dealer)
	if len(dealerIDs) > 0 {
		var dealerEntities []entity.VeryUserEntity
		cursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": dealerIDs}})
		if err != nil {
			return nil, err
		}
		defer cursor.Close(ctx)

		if err := cursor.All(ctx, &dealerEntities); err != nil {
			return nil, err
		}

		for _, dealer := range dealerEntities {
			dealers[dealer.Id] = masterAgent.Dealer{
				Id:           dealer.Id,
				FirstName:    dealer.Dealer.FirstName,
				LastName:     dealer.Dealer.LastName,
				IsRegistered: dealer.Status.Registration.IsRegistered,
			}
		}
	}

	var masterAgentData entity.VeryUserEntity
	err = userColl.FindOne(ctx, bson.M{"_id": masterAgentId}).Decode(&masterAgentData)
	if err != nil {
		return nil, err
	}

	masterAgentFirstname := ""
	masterAgentLastname := ""
	if masterAgentData.MasterAgent != nil {
		masterAgentFirstname = masterAgentData.MasterAgent.FirstName
		masterAgentLastname = masterAgentData.MasterAgent.LastName
	}

	masterAgentInfo := masterAgent.MasterAgent{
		Id:           masterAgentData.Id,
		FirstName:    masterAgentFirstname,
		LastName:     masterAgentLastname,
		IsRegistered: masterAgentData.Status.Registration.IsRegistered,
	}

	var masterAgentStores []masterAgent.Stores
	for _, store := range stores {
		dealerData := dealers[store.Dealer.Id]

		masterAgentStores = append(masterAgentStores, masterAgent.Stores{
			Id:           store.Id,
			BusinessName: store.BusinessName,
			TspId:        store.TspId,
			Email:        store.StoreEmail,
			Dealer:       dealerData,
			MasterAgent:  masterAgentInfo,
		})
	}

	return masterAgentStores, nil
}
