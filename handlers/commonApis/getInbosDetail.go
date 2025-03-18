package commonApis

import (
	"fmt"
	"tbvAssistant/database"
	inbox "tbvAssistant/dto/admin/inbox"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch inbox detail
// @Description Fetch inbox detail
// @Tags commonApis
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Param inboxId query string true "inboxId"
// @Produce json
// @Success 200 {object} inbox.InboxDetailResDto
// @Router /customerAdmin/common/get-inbox-detail [get]
func FetchInboxById(c *fiber.Ctx) error {
	id := c.Query("inboxId", "")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "inboxId is mandatory",
		})
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "Invalid ID format",
		})
	}

	var inboxData entity.InboxEntity
	err = database.GetCollection("inbox").FindOne(ctx, bson.M{"_id": objID}).Decode(&inboxData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(inbox.InboxDetailResDto{
				Status:  false,
				Message: "inbox not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "Failed to fetch inbox data: " + err.Error(),
		})
	}

	var userData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": inboxData.UserId}).Decode(&userData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(inbox.InboxDetailResDto{
				Status:  false,
				Message: "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "Failed to fetch user data: " + err.Error(),
		})
	}

	var firstName string
	var lastName string
	var email string
	var dialCode string
	var number string
	var position *string
	var pinCode *string
	var domain string
	var userStoreIds []primitive.ObjectID
	var address inbox.Address
	var permissions *[]inbox.Permissions
	var dealerId primitive.ObjectID
	switch userData.Role {
	case "dealer":
		firstName = userData.Dealer.FirstName
		lastName = userData.Dealer.LastName
		email = userData.Login.Email
		dialCode = userData.Dealer.MobileNumber.DialCode
		number = userData.Dealer.MobileNumber.Number
		if userData.Dealer.Stores != nil && len(userData.Dealer.Stores) > 0 {
			userStoreIds = userData.Dealer.Stores
		}
		pinCode = userData.Dealer.PinNumber
		address = inbox.Address{
			MainOfficeAddress: userData.Dealer.Address.MainOfficeAddress,
			City:              userData.Dealer.Address.City,
			State:             userData.Dealer.Address.State,
			Address:           userData.Dealer.Address.Address,
			ZipCode:           userData.Dealer.Address.ZipCode,
			ShortState:        userData.Dealer.Address.ShortState,
		}
		dealerId = userData.Id
		permissions = mapPermissionsInboxDetail(userData.Permissions)
	case "districtManager":
		firstName = userData.DistrictManager.FirstName
		lastName = userData.DistrictManager.LastName
		email = userData.Login.Email
		dialCode = userData.DistrictManager.MobileNumber.DialCode
		number = userData.DistrictManager.MobileNumber.Number
		pinCode = userData.DistrictManager.PinNumber
		address = inbox.Address{
			MainOfficeAddress: userData.DistrictManager.Address.MainOfficeAddress,
			ShortState:        userData.DistrictManager.Address.ShortState,
			City:              userData.DistrictManager.Address.City,
			State:             userData.DistrictManager.Address.State,
			Address:           userData.DistrictManager.Address.Address,
			ZipCode:           userData.DistrictManager.Address.ZipCode,
		}
		if userData.DistrictManager.Stores != nil && len(userData.DistrictManager.Stores) > 0 {
			userStoreIds = userData.DistrictManager.Stores
		}
		permissions = mapPermissionsInboxDetail(userData.Permissions)
		var dealerIDs []primitive.ObjectID
		if len(userStoreIds) > 0 {
			dealerFilter := bson.M{
				"dealer.stores":    bson.M{"$in": userStoreIds},
				"status.isDeleted": false,
				"status.isBlocked": false,
				"status.registration.registrationRequestStatus": "accepted",
			}

			dealerCursor, err := database.GetCollection("user").Find(ctx, dealerFilter)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
					Status:  false,
					Message: "Error fetching dealer details: " + err.Error(),
				})
			}
			defer dealerCursor.Close(ctx)

			for dealerCursor.Next(ctx) {
				var dealer entity.VeryUserEntity
				if err := dealerCursor.Decode(&dealer); err != nil {
					continue
				}
				dealerIDs = append(dealerIDs, dealer.Id)
			}
			dealerId = dealerIDs[0]
		}
	case "storeManager":
		firstName = userData.StoreManager.FirstName
		lastName = userData.StoreManager.LastName
		email = userData.Login.Email
		dialCode = userData.StoreManager.MobileNumber.DialCode
		number = userData.StoreManager.MobileNumber.Number
		pinCode = userData.StoreManager.PinNumber
		address = inbox.Address{
			MainOfficeAddress: userData.StoreManager.Address.MainOfficeAddress,
			City:              userData.StoreManager.Address.City,
			State:             userData.StoreManager.Address.State,
			Address:           userData.StoreManager.Address.Address,
			ZipCode:           userData.StoreManager.Address.ZipCode,
			ShortState:        userData.StoreManager.Address.ShortState,
		}
		if userData.StoreManager.Stores != nil && len(userData.StoreManager.Stores) > 0 {
			userStoreIds = userData.StoreManager.Stores
		}
		permissions = mapPermissionsInboxDetail(userData.Permissions)
		var dealerIDs []primitive.ObjectID
		if len(userStoreIds) > 0 {
			dealerFilter := bson.M{
				"dealer.stores":    bson.M{"$in": userStoreIds},
				"status.isDeleted": false,
				"status.isBlocked": false,
				"status.registration.registrationRequestStatus": "accepted",
			}

			dealerCursor, err := database.GetCollection("user").Find(ctx, dealerFilter)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
					Status:  false,
					Message: "Error fetching dealer details: " + err.Error(),
				})
			}
			defer dealerCursor.Close(ctx)

			for dealerCursor.Next(ctx) {
				var dealer entity.VeryUserEntity
				if err := dealerCursor.Decode(&dealer); err != nil {
					continue
				}
				dealerIDs = append(dealerIDs, dealer.Id)
			}
			dealerId = dealerIDs[0]
		}
	case "masterAgentRepresentative":
		firstName = userData.MasterAgentRepresentative.FirstName
		lastName = userData.MasterAgentRepresentative.LastName
		email = userData.Login.Email
		dialCode = userData.MasterAgentRepresentative.MobileNumber.DialCode
		number = userData.MasterAgentRepresentative.MobileNumber.Number
		position = &userData.MasterAgentRepresentative.Position
		domain = userData.MasterAgentRepresentative.Domain
		if userData.MasterAgentRepresentative.Stores != nil && len(userData.MasterAgentRepresentative.Stores) > 0 {
			userStoreIds = userData.MasterAgentRepresentative.Stores
		}
		permissions = mapPermissionsInboxDetail(userData.Permissions)
		var dealerIDs []primitive.ObjectID
		if len(userStoreIds) > 0 {
			dealerFilter := bson.M{
				"dealer.stores":    bson.M{"$in": userStoreIds},
				"status.isDeleted": false,
				"status.isBlocked": false,
				"status.registration.registrationRequestStatus": "accepted",
			}

			dealerCursor, err := database.GetCollection("user").Find(ctx, dealerFilter)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
					Status:  false,
					Message: "Error fetching dealer details: " + err.Error(),
				})
			}
			defer dealerCursor.Close(ctx)

			for dealerCursor.Next(ctx) {
				var dealer entity.VeryUserEntity
				if err := dealerCursor.Decode(&dealer); err != nil {
					continue
				}
				dealerIDs = append(dealerIDs, dealer.Id)
			}
			dealerId = dealerIDs[0]
		}
	case "storeAssistantManager":
		firstName = userData.StoreAssistantManager.FirstName
		lastName = userData.StoreAssistantManager.LastName
		email = userData.Login.Email
		dialCode = userData.StoreAssistantManager.MobileNumber.DialCode
		number = userData.StoreAssistantManager.MobileNumber.Number
		pinCode = userData.StoreAssistantManager.PinNumber
		address = inbox.Address{
			MainOfficeAddress: userData.StoreAssistantManager.Address.MainOfficeAddress,
			City:              userData.StoreAssistantManager.Address.City,
			State:             userData.StoreAssistantManager.Address.State,
			Address:           userData.StoreAssistantManager.Address.Address,
			ZipCode:           userData.StoreAssistantManager.Address.ZipCode,
			ShortState:        userData.StoreAssistantManager.Address.ShortState,
		}
		if userData.StoreAssistantManager.Stores != nil && len(userData.StoreAssistantManager.Stores) > 0 {
			userStoreIds = userData.StoreAssistantManager.Stores
		}
		permissions = mapPermissionsInboxDetail(userData.Permissions)
		var dealerIDs []primitive.ObjectID
		if len(userStoreIds) > 0 {
			dealerFilter := bson.M{
				"dealer.stores":    bson.M{"$in": userStoreIds},
				"status.isDeleted": false,
				"status.isBlocked": false,
				"status.registration.registrationRequestStatus": "accepted",
			}

			dealerCursor, err := database.GetCollection("user").Find(ctx, dealerFilter)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
					Status:  false,
					Message: "Error fetching dealer details: " + err.Error(),
				})
			}
			defer dealerCursor.Close(ctx)

			for dealerCursor.Next(ctx) {
				var dealer entity.VeryUserEntity
				if err := dealerCursor.Decode(&dealer); err != nil {
					continue
				}
				dealerIDs = append(dealerIDs, dealer.Id)
			}
			dealerId = dealerIDs[0]
		}
	case "storeAssociate":
		firstName = userData.StoreAssociate.FirstName
		lastName = userData.StoreAssociate.LastName
		email = userData.Login.Email
		dialCode = userData.StoreAssociate.MobileNumber.DialCode
		number = userData.StoreAssociate.MobileNumber.Number
		pinCode = userData.StoreAssociate.PinNumber
		address = inbox.Address{
			MainOfficeAddress: userData.StoreAssociate.Address.MainOfficeAddress,
			City:              userData.StoreAssociate.Address.City,
			State:             userData.StoreAssociate.Address.State,
			Address:           userData.StoreAssociate.Address.Address,
			ZipCode:           userData.StoreAssociate.Address.ZipCode,
			ShortState:        userData.StoreAssociate.Address.ShortState,
		}
		if userData.StoreAssociate.Stores != nil && len(userData.StoreAssociate.Stores) > 0 {
			userStoreIds = userData.StoreAssociate.Stores
		}
		permissions = mapPermissionsInboxDetail(userData.Permissions)
		var dealerIDs []primitive.ObjectID
		if len(userStoreIds) > 0 {
			dealerFilter := bson.M{
				"dealer.stores":    bson.M{"$in": userStoreIds},
				"status.isDeleted": false,
				"status.isBlocked": false,
				"status.registration.registrationRequestStatus": "accepted",
			}

			dealerCursor, err := database.GetCollection("user").Find(ctx, dealerFilter)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
					Status:  false,
					Message: "Error fetching dealer details: " + err.Error(),
				})
			}
			defer dealerCursor.Close(ctx)

			for dealerCursor.Next(ctx) {
				var dealer entity.VeryUserEntity
				if err := dealerCursor.Decode(&dealer); err != nil {
					continue
				}
				dealerIDs = append(dealerIDs, dealer.Id)
			}
			dealerId = dealerIDs[0]
		}
	case "operation":
		firstName = userData.Operation.FirstName
		lastName = userData.Operation.LastName
		email = userData.Login.Email
		dialCode = userData.Operation.MobileNumber.DialCode
		number = userData.Operation.MobileNumber.Number
		pinCode = userData.Operation.PinNumber
		address = inbox.Address{
			MainOfficeAddress: userData.Operation.Address.MainOfficeAddress,
			City:              userData.Operation.Address.City,
			State:             userData.Operation.Address.State,
			Address:           userData.Operation.Address.Address,
			ZipCode:           userData.Operation.Address.ZipCode,
			ShortState:        userData.Operation.Address.ShortState,
		}
		if userData.Operation.Stores != nil && len(userData.Operation.Stores) > 0 {
			userStoreIds = userData.Operation.Stores
		}
		permissions = mapPermissionsInboxDetail(userData.Permissions)
		var dealerIDs []primitive.ObjectID
		if len(userStoreIds) > 0 {
			dealerFilter := bson.M{
				"dealer.stores":    bson.M{"$in": userStoreIds},
				"status.isDeleted": false,
				"status.isBlocked": false,
				"status.registration.registrationRequestStatus": "accepted",
			}

			dealerCursor, err := database.GetCollection("user").Find(ctx, dealerFilter)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
					Status:  false,
					Message: "Error fetching dealer details: " + err.Error(),
				})
			}
			defer dealerCursor.Close(ctx)

			for dealerCursor.Next(ctx) {
				var dealer entity.VeryUserEntity
				if err := dealerCursor.Decode(&dealer); err != nil {
					continue
				}
				dealerIDs = append(dealerIDs, dealer.Id)
			}
			dealerId = dealerIDs[0]
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
			Status:  false,
			Message: "Invalid role",
		})
	}

	var districtDetails []inbox.Districts
	var standaloneStoreIds []primitive.ObjectID
	if userData.Role == "districtManager" {
		districtDetails, standaloneStoreIds, err = fetchDistrictsByStores(userStoreIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
				Status:  false,
				Message: "Failed to fetch district details: " + err.Error(),
			})
		}
	}

	storeIDsToFetch := standaloneStoreIds
	if userData.Role != "districtManager" {
		storeIDsToFetch = userStoreIds
	}

	var storeDetails []inbox.Stores
	if len(storeIDsToFetch) > 0 {
		storeDetails, err = fetchStoresByIds(storeIDsToFetch)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(inbox.InboxDetailResDto{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(inbox.InboxDetailResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		InboxDetailRes: inbox.InboxDetailRes{
			Id:        inboxData.Id,
			UserId:    userData.Id,
			FirstName: firstName,
			Domain:    &domain,
			Role:      userData.Role,
			LastName:  lastName,
			Position:  position,
			DealerId:  dealerId,
			Email:     email,
			MobileNumber: inbox.MobileNumber{
				DialCode: dialCode,
				Number:   number,
			},
			Districts:   &districtDetails,
			PinNumber:   pinCode,
			Address:     &address,
			Stores:      storeDetails,
			Permissions: permissions,
		},
	})
}

func fetchStoresByIds(userStoreIds []primitive.ObjectID) ([]inbox.Stores, error) {
	storeColl := database.GetCollection("store")
	userColl := database.GetCollection("user")

	if len(userStoreIds) == 0 {
		return []inbox.Stores{}, nil
	}

	filter := bson.M{
		"_id": bson.M{
			"$in": userStoreIds,
		},
	}

	cursor, err := storeColl.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var stores []entity.VeryNewStoreEntity
	if err := cursor.All(ctx, &stores); err != nil {
		return nil, err
	}

	masterAgentIDs := make(map[primitive.ObjectID]bool)
	dealerIDs := make(map[primitive.ObjectID]bool)

	for _, store := range stores {
		if !store.MasterAgent.Id.IsZero() {
			masterAgentIDs[store.MasterAgent.Id] = true
		}
		if !store.Dealer.Id.IsZero() {
			dealerIDs[store.Dealer.Id] = true
		}
	}

	masterAgents, err := fetchUsersByIds(userColl, masterAgentIDs)
	if err != nil {
		return nil, err
	}

	dealers, err := fetchUsersByIds(userColl, dealerIDs)
	if err != nil {
		return nil, err
	}

	var storeList []inbox.Stores
	for _, store := range stores {
		storeList = append(storeList, inbox.Stores{
			Id:           store.Id,
			BusinessName: store.BusinessName,
			TspId:        store.TspId,
			Email:        store.StoreEmail,
			Dealer: inbox.Dealer{
				Id:           store.Dealer.Id,
				FirstName:    store.Dealer.FirstName,
				LastName:     store.Dealer.LastName,
				IsRegistered: dealers[store.Dealer.Id],
			},
			MasterAgent: inbox.MasterAgent{
				Id:           store.MasterAgent.Id,
				FirstName:    store.MasterAgent.FirstName,
				LastName:     store.MasterAgent.LastName,
				IsRegistered: masterAgents[store.MasterAgent.Id],
			},
		})
	}

	return storeList, nil
}

func fetchUsersByIds(userColl *mongo.Collection, idMap map[primitive.ObjectID]bool) (map[primitive.ObjectID]bool, error) {
	ids := make([]primitive.ObjectID, 0, len(idMap))
	for id := range idMap {
		ids = append(ids, id)
	}

	users := make(map[primitive.ObjectID]bool)
	if len(ids) > 0 {
		cursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
		if err != nil {
			return nil, err
		}
		defer cursor.Close(ctx)

		var userEntities []entity.VeryUserEntity
		if err := cursor.All(ctx, &userEntities); err != nil {
			return nil, err
		}

		for _, user := range userEntities {
			users[user.Id] = user.Status.Registration.IsRegistered
		}
	}
	return users, nil
}

func mapPermissionsInboxDetail(entityPermissions *[]entity.PermissionsData) *[]inbox.Permissions {
	if entityPermissions == nil {
		return nil
	}

	result := make([]inbox.Permissions, len(*entityPermissions))
	for i, permission := range *entityPermissions {
		mappedPermissions := make([]inbox.PermissionsEntityPart, len(permission.Permissions))
		for j, permEntity := range permission.Permissions {
			var subPermissions []inbox.SubPermissions
			if permEntity.SubPermissions != nil {
				subPermissions = make([]inbox.SubPermissions, len(*permEntity.SubPermissions))
				for k, subPerm := range *permEntity.SubPermissions {
					subPermissions[k] = inbox.SubPermissions{
						Title: subPerm.Title,
						Tag:   subPerm.Tag,
					}
				}
			}

			mappedPermissions[j] = inbox.PermissionsEntityPart{
				Title:          permEntity.Title,
				Tag:            permEntity.Tag,
				SubPermissions: &subPermissions,
			}
		}

		result[i] = inbox.Permissions{
			ToolName:    permission.ToolName,
			Tool:        permission.Tool,
			Permissions: mappedPermissions,
		}
	}
	return &result
}

func fetchDistrictsByStores(storeIds []primitive.ObjectID) ([]inbox.Districts, []primitive.ObjectID, error) {
	if len(storeIds) == 0 {
		return nil, nil, fmt.Errorf("storeIds array is empty")
	}
	var districtDetails []inbox.Districts
	var standaloneStores []primitive.ObjectID
	collection := database.GetCollection("district")
	filter := bson.M{"stores": bson.M{"$in": storeIds}, "isDeleted": false}
	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, nil, err
	}
	defer cursor.Close(ctx)

	districtStoreMap := make(map[primitive.ObjectID]bool)
	var allDistrictStores []primitive.ObjectID

	for cursor.Next(ctx) {
		var district entity.DistrictEntity
		if err := cursor.Decode(&district); err != nil {
			return nil, nil, err
		}
		var districtStores []inbox.DistrictStores
		for _, storeID := range district.Stores {
			districtStores = append(districtStores, inbox.DistrictStores{
				Id:           storeID,
				BusinessName: "",
			})
			districtStoreMap[storeID] = true
			allDistrictStores = append(allDistrictStores, storeID)
		}
		districtDetails = append(districtDetails, inbox.Districts{
			Id:     district.Id,
			Name:   district.Name,
			Stores: districtStores,
		})
	}

	if len(allDistrictStores) > 0 {
		storeCollection := database.GetCollection("store")
		storeFilter := bson.M{"_id": bson.M{"$in": allDistrictStores}}
		storeCursor, err := storeCollection.Find(ctx, storeFilter)
		if err != nil {
			return nil, nil, err
		}
		defer storeCursor.Close(ctx)

		storeNameMap := make(map[primitive.ObjectID]string)
		for storeCursor.Next(ctx) {
			var store entity.VeryNewStoreEntity
			if err := storeCursor.Decode(&store); err != nil {
				return nil, nil, err
			}
			storeNameMap[store.Id] = store.BusinessName
		}

		for i, district := range districtDetails {
			for j, store := range district.Stores {
				if name, exists := storeNameMap[store.Id]; exists {
					districtDetails[i].Stores[j].BusinessName = name
				}
			}
		}
	}

	for _, id := range storeIds {
		if !districtStoreMap[id] {
			standaloneStores = append(standaloneStores, id)
		}
	}

	return districtDetails, standaloneStores, nil
}
