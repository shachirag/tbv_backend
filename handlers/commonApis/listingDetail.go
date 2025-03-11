package commonApis

import (
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/commonApis"

	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch listing detail
// @Description Fetch listing detail
// @Tags commonApis
// @Accept application/json
// @Param id query string true "id"
// @Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} commonApis.GetTabDetailRes
// @Router /customerAdmin/common/listing-detail [get]
func ListingDetail(c *fiber.Ctx) error {
	id := c.Query("id", "")
	userColl := database.GetCollection("user")

	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.GetTabDetailRes{
			Status:  false,
			Message: "id is mandatory",
		})
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.GetTabDetailRes{
			Status:  false,
			Message: "Invalid ID format",
		})
	}

	var userData entity.VeryUserEntity
	err = userColl.FindOne(ctx, bson.M{"_id": objID}).Decode(&userData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(commonApis.GetTabDetailRes{
				Status:  false,
				Message: "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabDetailRes{
			Status:  false,
			Message: "internal server error" + err.Error(),
		})
	}

	var customerRes commonApis.TabDetailRes
	switch userData.Role {
	case "districtManager":
		storeFilter := bson.M{
			"_id": bson.M{
				"$in": userData.DistrictManager.Stores,
			},
		}

		var storeDetails []commonApis.Stores
		cursor, err := database.GetCollection("store").Find(ctx, storeFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabDetailRes{
				Status:  false,
				Message: "Error fetching store details: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		for cursor.Next(ctx) {
			var store entity.VeryNewStoreEntity
			if err := cursor.Decode(&store); err != nil {
				continue
			}
			storeDetails = append(storeDetails, commonApis.Stores{
				Id:    store.Id,
				Name:  store.BusinessName,
				TspId: store.TspId,
			})
		}

		dealerFilter := bson.M{
			"dealer.stores": bson.M{"$in": userData.DistrictManager.Stores},
		}

		dealerCursor, err := database.GetCollection("user").Find(ctx, dealerFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabDetailRes{
				Status:  false,
				Message: "Error fetching dealer details: " + err.Error(),
			})
		}
		defer dealerCursor.Close(ctx)

		var dealerIDs []primitive.ObjectID
		for dealerCursor.Next(ctx) {
			var dealer entity.VeryUserEntity
			if err := dealerCursor.Decode(&dealer); err != nil {
				continue
			}
			dealerIDs = append(dealerIDs, dealer.Id)
		}

		customerRes = commonApis.TabDetailRes{
			Id:            userData.Id,
			Role:          userData.Role,
			RoleShortName: userData.RoleShortName,
			FirstName:     userData.DistrictManager.FirstName,
			LastName:      userData.DistrictManager.LastName,
			Email:         userData.Login.Email,
			DealerId:      dealerIDs[0],
			MobileNumber: commonApis.MobileNumber{
				DialCode: userData.DistrictManager.MobileNumber.DialCode,
				Number:   userData.DistrictManager.MobileNumber.Number,
			},
			PinNumber: userData.DistrictManager.PinNumber,
			Stores:    storeDetails,
			Districts: &userData.DistrictManager.Districts,
			Address: commonApis.StoreAddress{
				MainOfficeAddress: userData.DistrictManager.Address.MainOfficeAddress,
				Address:           userData.DistrictManager.Address.Address,
				ZipCode:           userData.DistrictManager.Address.ZipCode,
				State:             userData.DistrictManager.Address.State,
				ShortState:        userData.DistrictManager.Address.ShortState,
				City:              userData.DistrictManager.Address.City,
			},
			Permissions: mapPermissionsDetail(userData.Permissions),
		}
	case "storeManager":
		storeFilter := bson.M{
			"_id": bson.M{
				"$in": userData.StoreManager.Stores,
			},
		}

		var storeDetails []commonApis.Stores
		cursor, err := database.GetCollection("store").Find(ctx, storeFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabDetailRes{
				Status:  false,
				Message: "Error fetching store details: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		for cursor.Next(ctx) {
			var store entity.VeryNewStoreEntity
			if err := cursor.Decode(&store); err != nil {
				continue
			}
			storeDetails = append(storeDetails, commonApis.Stores{
				Id:   store.Id,
				Name: store.BusinessName,
			})
		}

		dealerFilter := bson.M{
			"dealer.stores": bson.M{"$in": userData.StoreManager.Stores},
		}

		dealerCursor, err := database.GetCollection("user").Find(ctx, dealerFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabDetailRes{
				Status:  false,
				Message: "Error fetching dealer details: " + err.Error(),
			})
		}
		defer dealerCursor.Close(ctx)

		var dealerIDs []primitive.ObjectID
		for dealerCursor.Next(ctx) {
			var dealer entity.VeryUserEntity
			if err := dealerCursor.Decode(&dealer); err != nil {
				continue
			}
			dealerIDs = append(dealerIDs, dealer.Id)
		}

		customerRes = commonApis.TabDetailRes{
			Id:            userData.Id,
			Role:          userData.Role,
			RoleShortName: userData.RoleShortName,
			FirstName:     userData.StoreManager.FirstName,
			LastName:      userData.StoreManager.LastName,
			Email:         userData.Login.Email,
			MobileNumber: commonApis.MobileNumber{
				DialCode: userData.StoreManager.MobileNumber.DialCode,
				Number:   userData.StoreManager.MobileNumber.Number,
			},
			DealerId:  dealerIDs[0],
			Stores:    storeDetails,
			PinNumber: userData.StoreManager.PinNumber,
			Address: commonApis.StoreAddress{
				MainOfficeAddress: userData.StoreManager.Address.MainOfficeAddress,
				Address:           userData.StoreManager.Address.Address,
				ZipCode:           userData.StoreManager.Address.ZipCode,
				State:             userData.StoreManager.Address.State,
				City:              userData.StoreManager.Address.City,
				ShortState:        userData.StoreManager.Address.ShortState,
			},
			Permissions: mapPermissionsDetail(userData.Permissions),
		}
	case "storeAssistantManager":
		storeFilter := bson.M{
			"_id": bson.M{
				"$in": userData.StoreAssistantManager.Stores,
			},
		}

		var storeDetails []commonApis.Stores
		cursor, err := database.GetCollection("store").Find(ctx, storeFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabDetailRes{
				Status:  false,
				Message: "Error fetching store details: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		for cursor.Next(ctx) {
			var store entity.VeryNewStoreEntity
			if err := cursor.Decode(&store); err != nil {
				continue
			}
			storeDetails = append(storeDetails, commonApis.Stores{
				Id:   store.Id,
				Name: store.BusinessName,
			})
		}

		dealerFilter := bson.M{
			"dealer.stores": bson.M{"$in": userData.StoreAssistantManager.Stores},
		}

		dealerCursor, err := database.GetCollection("user").Find(ctx, dealerFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabDetailRes{
				Status:  false,
				Message: "Error fetching dealer details: " + err.Error(),
			})
		}
		defer dealerCursor.Close(ctx)

		var dealerIDs []primitive.ObjectID
		for dealerCursor.Next(ctx) {
			var dealer entity.VeryUserEntity
			if err := dealerCursor.Decode(&dealer); err != nil {
				continue
			}
			dealerIDs = append(dealerIDs, dealer.Id)
		}

		customerRes = commonApis.TabDetailRes{
			Id:            userData.Id,
			Role:          userData.Role,
			RoleShortName: userData.RoleShortName,
			FirstName:     userData.StoreAssistantManager.FirstName,
			LastName:      userData.StoreAssistantManager.LastName,
			Email:         userData.Login.Email,
			DealerId:      dealerIDs[0],
			Stores:        storeDetails,
			MobileNumber: commonApis.MobileNumber{
				DialCode: userData.StoreAssistantManager.MobileNumber.DialCode,
				Number:   userData.StoreAssistantManager.MobileNumber.Number,
			},
			PinNumber: userData.StoreAssistantManager.PinNumber,
			Address: commonApis.StoreAddress{
				MainOfficeAddress: userData.StoreAssistantManager.Address.MainOfficeAddress,
				Address:           userData.StoreAssistantManager.Address.Address,
				ZipCode:           userData.StoreAssistantManager.Address.ZipCode,
				State:             userData.StoreAssistantManager.Address.State,
				ShortState:        userData.StoreAssistantManager.Address.ShortState,
				City:              userData.StoreAssistantManager.Address.City,
			},
			Permissions: mapPermissionsDetail(userData.Permissions),
		}
	case "storeAssociate":
		storeFilter := bson.M{
			"_id": bson.M{
				"$in": userData.StoreAssociate.Stores,
			},
		}

		var storeDetails []commonApis.Stores
		cursor, err := database.GetCollection("store").Find(ctx, storeFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabDetailRes{
				Status:  false,
				Message: "Error fetching store details: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		for cursor.Next(ctx) {
			var store entity.VeryNewStoreEntity
			if err := cursor.Decode(&store); err != nil {
				continue
			}
			storeDetails = append(storeDetails, commonApis.Stores{
				Id:   store.Id,
				Name: store.BusinessName,
			})
		}

		dealerFilter := bson.M{
			"dealer.stores": bson.M{"$in": userData.StoreAssociate.Stores},
		}

		dealerCursor, err := database.GetCollection("user").Find(ctx, dealerFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabDetailRes{
				Status:  false,
				Message: "Error fetching dealer details: " + err.Error(),
			})
		}
		defer dealerCursor.Close(ctx)

		var dealerIDs []primitive.ObjectID
		for dealerCursor.Next(ctx) {
			var dealer entity.VeryUserEntity
			if err := dealerCursor.Decode(&dealer); err != nil {
				continue
			}
			dealerIDs = append(dealerIDs, dealer.Id)
		}

		customerRes = commonApis.TabDetailRes{
			Id:            userData.Id,
			Role:          userData.Role,
			RoleShortName: userData.RoleShortName,
			FirstName:     userData.StoreAssociate.FirstName,
			LastName:      userData.StoreAssociate.LastName,
			Email:         userData.Login.Email,
			Stores:        storeDetails,
			DealerId:      dealerIDs[0],
			MobileNumber: commonApis.MobileNumber{
				DialCode: userData.StoreAssociate.MobileNumber.DialCode,
				Number:   userData.StoreAssociate.MobileNumber.Number,
			},
			PinNumber: userData.StoreAssociate.PinNumber,
			Address: commonApis.StoreAddress{
				MainOfficeAddress: userData.StoreAssociate.Address.MainOfficeAddress,
				Address:           userData.StoreAssociate.Address.Address,
				ZipCode:           userData.StoreAssociate.Address.ZipCode,
				State:             userData.StoreAssociate.Address.State,
				ShortState:        userData.StoreAssociate.Address.ShortState,
				City:              userData.StoreAssociate.Address.City,
			},
			Permissions: mapPermissionsDetail(userData.Permissions),
		}
	case "operation":
		storeFilter := bson.M{
			"_id": bson.M{
				"$in": userData.Operation.Stores,
			},
		}

		var storeDetails []commonApis.Stores
		cursor, err := database.GetCollection("store").Find(ctx, storeFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabDetailRes{
				Status:  false,
				Message: "Error fetching store details: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		for cursor.Next(ctx) {
			var store entity.VeryNewStoreEntity
			if err := cursor.Decode(&store); err != nil {
				continue
			}
			storeDetails = append(storeDetails, commonApis.Stores{
				Id:   store.Id,
				Name: store.BusinessName,
			})
		}

		dealerFilter := bson.M{
			"dealer.stores": bson.M{"$in": userData.Operation.Stores},
		}

		// var dealers []entity.VeryUserEntity
		dealerCursor, err := database.GetCollection("user").Find(ctx, dealerFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetTabDetailRes{
				Status:  false,
				Message: "Error fetching dealer details: " + err.Error(),
			})
		}
		defer dealerCursor.Close(ctx)

		var dealerIDs []primitive.ObjectID
		for dealerCursor.Next(ctx) {
			var dealer entity.VeryUserEntity
			if err := dealerCursor.Decode(&dealer); err != nil {
				continue
			}
			dealerIDs = append(dealerIDs, dealer.Id)
		}

		customerRes = commonApis.TabDetailRes{
			Id:            userData.Id,
			Role:          userData.Role,
			RoleShortName: userData.RoleShortName,
			FirstName:     userData.Operation.FirstName,
			LastName:      userData.Operation.LastName,
			Email:         userData.Login.Email,
			Stores:        storeDetails,
			MobileNumber: commonApis.MobileNumber{
				DialCode: userData.Operation.MobileNumber.DialCode,
				Number:   userData.Operation.MobileNumber.Number,
			},
			DealerId:  dealerIDs[0],
			PinNumber: userData.Operation.PinNumber,
			Address: commonApis.StoreAddress{
				MainOfficeAddress: userData.Operation.Address.MainOfficeAddress,
				Address:           userData.Operation.Address.Address,
				ZipCode:           userData.Operation.Address.ZipCode,
				State:             userData.Operation.Address.State,
				City:              userData.Operation.Address.City,
				ShortState:        userData.Operation.Address.ShortState,
			},
			Permissions: mapPermissionsDetail(userData.Permissions),
		}
	default:
		return c.Status(fiber.StatusForbidden).JSON(commonApis.GetTabDetailRes{
			Status:  false,
			Message: "Invaild Role",
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.GetTabDetailRes{
		Status:  true,
		Message: "Data fetched Successfully",
		DataRes: customerRes,
	})
}

func mapPermissionsDetail(entityPermissions *[]entity.PermissionsData) *[]commonApis.Permissions {
	if entityPermissions == nil {
		return nil
	}

	result := make([]commonApis.Permissions, len(*entityPermissions))
	for i, permission := range *entityPermissions {

		mappedPermissions := make([]commonApis.PermissionsEntityPartDetail, len(permission.Permissions))
		for j, permEntity := range permission.Permissions {
			var subPermissions []commonApis.SubPermissions
			if permEntity.SubPermissions != nil {
				subPermissions = make([]commonApis.SubPermissions, len(*permEntity.SubPermissions))
				for k, subPerm := range *permEntity.SubPermissions {
					subPermissions[k] = commonApis.SubPermissions{
						Title: subPerm.Title,
						Tag:   subPerm.Tag,
					}
				}
			}

			mappedPermissions[j] = commonApis.PermissionsEntityPartDetail{
				Title:          permEntity.Title,
				Tag:            permEntity.Tag,
				SubPermissions: &subPermissions,
			}
		}

		result[i] = commonApis.Permissions{
			ToolName:    permission.ToolName,
			Tool:        permission.Tool,
			Permissions: mappedPermissions,
		}
	}
	return &result
}
