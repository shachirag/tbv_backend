package auth

import (
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	middleware "tbvAssistant/dto/middleware"

	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch customer By ID
// @Description Fetch customer By ID
// @Tags customer authorization
// @Accept application/json
//
// @Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} customerAuth.LoginCustomerResDto
// @Router /customerAdmin/profile/get-customer-data [get]
func FetchCustomerById(c *fiber.Ctx) error {

	middlewareData := middleware.GetMiddlewareData(c)

	userColl := database.GetCollection("user")

	var userDate entity.VeryUserEntity
	err := userColl.FindOne(ctx, bson.M{"_id": middlewareData.Id}).Decode(&userDate)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "internal server error" + err.Error(),
		})
	}

	isAddSaleEntry := false
	if userDate.Permissions != nil {
		for _, permission := range *userDate.Permissions {
			if permission.Tool == "salesEntry" {
				for _, entity := range permission.Permissions {
					if entity.Tag == "create" {
						isAddSaleEntry = true
						break
					}
				}
			}
		}
	}

	isAddIncident := false
	if userDate.Permissions != nil {
		for _, permission := range *userDate.Permissions {
			if permission.Tool == "incidentReports" {
				for _, entity := range permission.Permissions {
					if entity.Tag == "create" {
						isAddIncident = true
						break
					}
				}
			}
		}
	}

	listings := []customerAuth.Listing{}
	if userDate.Role != "admin" {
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

		allowedRoles, exists := roleListings[userDate.Role]
		if !exists {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Invalid Role",
			})
		}

		for _, r := range allowedRoles.roles {
			listings = append(listings, customerAuth.Listing{
				Name:     r,
				IsAdd:    allowedRoles.isAdd,
				IsEdit:   allowedRoles.isEdit,
				IsDelete: allowedRoles.isDelete,
			})
		}
	}

	var customerRes customerAuth.CustomerResDto
	switch userDate.Role {
	case "admin":
		customerRes = customerAuth.CustomerResDto{
			Id:            userDate.Id,
			Role:          userDate.Role,
			RoleShortName: userDate.RoleShortName,
			FirstName:     userDate.Admin.FirstName,
			LastName:      userDate.Admin.LastName,
			Status:        userDate.Status.Registration.RegistrationRequestStatus,
			Email:         userDate.Login.Email,
			Listing:       nil,
			IsAddIncident: isAddIncident,
			Image:         userDate.Admin.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.Admin.MobileNumber.DialCode,
				Number:   userDate.Admin.MobileNumber.Number,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "dealer":
		storeIds := []primitive.ObjectID{}
		if userDate.Dealer != nil {
			storeIds = userDate.Dealer.Stores
		}

		storeDetails, err := fetchStoresByIds(storeIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}
		customerRes = customerAuth.CustomerResDto{
			Id:            userDate.Id,
			Role:          userDate.Role,
			RoleShortName: userDate.RoleShortName,
			FirstName:     userDate.Dealer.FirstName,
			LastName:      userDate.Dealer.LastName,
			Email:         userDate.Login.Email,
			Status:        userDate.Status.Registration.RegistrationRequestStatus,
			Image:         userDate.Dealer.Image,
			Listing:       &listings,
			Stores:        &storeDetails,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.Dealer.MobileNumber.DialCode,
				Number:   userDate.Dealer.MobileNumber.Number,
			},
			IsAddSaleEntry: isAddSaleEntry,
			IsAddIncident:  isAddIncident,
			PinNumber:      userDate.Dealer.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.Dealer.Address.MainOfficeAddress,
				Address:           userDate.Dealer.Address.Address,
				ZipCode:           userDate.Dealer.Address.ZipCode,
				State:             userDate.Dealer.Address.State,
				City:              userDate.Dealer.Address.City,
				ShortState:        userDate.Dealer.Address.ShortState,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "masterAgent":
		storeIds := []primitive.ObjectID{}
		if userDate.MasterAgent != nil {
			storeIds = userDate.MasterAgent.Stores
		}

		storeDetails, err := fetchStoresByIds(storeIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}

		var masterAgentRepsData []entity.VeryUserEntity
		masterAgentRepresentativeFilter := bson.M{
			"masterAgentRepresentative.masterAgentId": userDate.Id,
			"status.isDeleted":                        false,
			"status.isBlocked":                        false,
			"status.registration.registrationRequestStatus": bson.M{
				"$in": []string{"pending", "accepted"},
			},
		}

		cur, err := database.GetCollection("user").Find(ctx, masterAgentRepresentativeFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Failed to fetch master agent representatives: " + err.Error(),
			})
		}
		defer cur.Close(ctx)

		err = cur.All(ctx, &masterAgentRepsData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Failed to decode master agent representatives: " + err.Error(),
			})
		}

		var masterAgentReps []customerAuth.MasterAgentRep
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
			masterAgentReps = append(masterAgentReps, customerAuth.MasterAgentRep{
				Id:           masterAgentRep.Id,
				RepName:      firstName + " " + lastName,
				RepMobile:    dialCode + " " + number,
				RepPosition:  position,
				Email:        masterAgentRep.Login.Email,
				IsRegistered: masterAgentRep.Status.Registration.IsRegistered,
			})
		}

		customerRes = customerAuth.CustomerResDto{
			Id:             userDate.Id,
			Role:           userDate.Role,
			Listing:        &listings,
			Domain:         &userDate.MasterAgent.Domain,
			RoleShortName:  userDate.RoleShortName,
			FirstName:      userDate.MasterAgent.FirstName,
			LastName:       userDate.MasterAgent.LastName,
			Email:          userDate.Login.Email,
			Landline:       &userDate.MasterAgent.Landline,
			Status:         userDate.Status.Registration.RegistrationRequestStatus,
			Image:          userDate.MasterAgent.Image,
			Stores:         &storeDetails,
			MasterAgentRep: &masterAgentReps,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.MasterAgent.MobileNumber.DialCode,
				Number:   userDate.MasterAgent.MobileNumber.Number,
			},
			IsMasterAgentAutoApprovaluest: &userDate.MasterAgent.IsApprovalReqIsMasterAgentAutoApprovaluest,
			IsAddSaleEntry:                isAddSaleEntry,
			IsAddIncident:                 isAddIncident,
			PinNumber:                     userDate.MasterAgent.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.MasterAgent.Address.MainOfficeAddress,
				Address:           userDate.MasterAgent.Address.Address,
				ZipCode:           userDate.MasterAgent.Address.ZipCode,
				State:             userDate.MasterAgent.Address.State,
				ShortState:        userDate.MasterAgent.Address.ShortState,
				City:              userDate.MasterAgent.Address.City,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "masterAgentRepresentative":
		storeIds := []primitive.ObjectID{}
		if userDate.MasterAgentRepresentative != nil {
			storeIds = userDate.MasterAgentRepresentative.Stores
		}

		storeDetails, err := fetchStoresByIds(storeIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}

		customerRes = customerAuth.CustomerResDto{
			Id:            userDate.Id,
			Role:          userDate.Role,
			Listing:       &listings,
			Domain:        &userDate.MasterAgentRepresentative.Domain,
			RoleShortName: userDate.RoleShortName,
			FirstName:     userDate.MasterAgentRepresentative.FirstName,
			LastName:      userDate.MasterAgentRepresentative.LastName,
			Email:         userDate.Login.Email,
			Status:        userDate.Status.Registration.RegistrationRequestStatus,
			Image:         userDate.MasterAgentRepresentative.Image,
			Stores:        &storeDetails,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.MasterAgentRepresentative.MobileNumber.DialCode,
				Number:   userDate.MasterAgentRepresentative.MobileNumber.Number,
			},
			IsAddSaleEntry: isAddSaleEntry,
			IsAddIncident:  isAddIncident,
			Position:       &userDate.MasterAgentRepresentative.Position,
			Permissions:    mapPermissions(userDate.Permissions),
		}
	case "districtManager":
		storeIds := []primitive.ObjectID{}
		if userDate.DistrictManager != nil {
			storeIds = userDate.DistrictManager.Stores
		}

		storeDetails, err := fetchStoresByIds(storeIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}
		customerRes = customerAuth.CustomerResDto{
			Id:            userDate.Id,
			Role:          userDate.Role,
			RoleShortName: userDate.RoleShortName,
			Listing:       &listings,
			Stores:        &storeDetails,
			FirstName:     userDate.DistrictManager.FirstName,
			LastName:      userDate.DistrictManager.LastName,
			Status:        userDate.Status.Registration.RegistrationRequestStatus,
			Email:         userDate.Login.Email,
			Image:         userDate.DistrictManager.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.DistrictManager.MobileNumber.DialCode,
				Number:   userDate.DistrictManager.MobileNumber.Number,
			},
			IsAddSaleEntry: isAddSaleEntry,
			IsAddIncident:  isAddIncident,
			PinNumber:      userDate.DistrictManager.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.DistrictManager.Address.MainOfficeAddress,
				Address:           userDate.DistrictManager.Address.Address,
				ShortState:        userDate.DistrictManager.Address.ShortState,
				ZipCode:           userDate.DistrictManager.Address.ZipCode,
				State:             userDate.DistrictManager.Address.State,
				City:              userDate.DistrictManager.Address.City,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "storeManager":
		storeIds := []primitive.ObjectID{}
		if userDate.StoreManager != nil {
			storeIds = userDate.StoreManager.Stores
		}

		storeDetails, err := fetchStoresByIds(storeIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}
		customerRes = customerAuth.CustomerResDto{
			Id:             userDate.Id,
			Role:           userDate.Role,
			RoleShortName:  userDate.RoleShortName,
			FirstName:      userDate.StoreManager.FirstName,
			LastName:       userDate.StoreManager.LastName,
			Email:          userDate.Login.Email,
			Status:         userDate.Status.Registration.RegistrationRequestStatus,
			Image:          userDate.StoreManager.Image,
			Listing:        &listings,
			IsAddSaleEntry: isAddSaleEntry,
			IsAddIncident:  isAddIncident,
			Stores:         &storeDetails,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.StoreManager.MobileNumber.DialCode,
				Number:   userDate.StoreManager.MobileNumber.Number,
			},
			PinNumber: userDate.StoreManager.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.StoreManager.Address.MainOfficeAddress,
				Address:           userDate.StoreManager.Address.Address,
				ShortState:        userDate.StoreManager.Address.ShortState,
				ZipCode:           userDate.StoreManager.Address.ZipCode,
				State:             userDate.StoreManager.Address.State,
				City:              userDate.StoreManager.Address.City,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "storeAssistantManager":
		storeIds := []primitive.ObjectID{}
		if userDate.StoreAssistantManager != nil {
			storeIds = userDate.StoreAssistantManager.Stores
		}

		storeDetails, err := fetchStoresByIds(storeIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}
		customerRes = customerAuth.CustomerResDto{
			Id:             userDate.Id,
			Role:           userDate.Role,
			RoleShortName:  userDate.RoleShortName,
			FirstName:      userDate.StoreAssistantManager.FirstName,
			LastName:       userDate.StoreAssistantManager.LastName,
			Email:          userDate.Login.Email,
			Image:          userDate.StoreAssistantManager.Image,
			Listing:        &listings,
			IsAddSaleEntry: isAddSaleEntry,
			IsAddIncident:  isAddIncident,
			Stores:         &storeDetails,
			Status:         userDate.Status.Registration.RegistrationRequestStatus,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.StoreAssistantManager.MobileNumber.DialCode,
				Number:   userDate.StoreAssistantManager.MobileNumber.Number,
			},
			PinNumber: userDate.StoreAssistantManager.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.StoreAssistantManager.Address.MainOfficeAddress,
				Address:           userDate.StoreAssistantManager.Address.Address,
				ShortState:        userDate.StoreAssistantManager.Address.ShortState,
				ZipCode:           userDate.StoreAssistantManager.Address.ZipCode,
				State:             userDate.StoreAssistantManager.Address.State,
				City:              userDate.StoreAssistantManager.Address.City,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "storeAssociate":
		storeIds := []primitive.ObjectID{}
		if userDate.StoreAssociate != nil {
			storeIds = userDate.StoreAssociate.Stores
		}

		storeDetails, err := fetchStoresByIds(storeIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}
		customerRes = customerAuth.CustomerResDto{
			Id:             userDate.Id,
			Role:           userDate.Role,
			RoleShortName:  userDate.RoleShortName,
			FirstName:      userDate.StoreAssociate.FirstName,
			LastName:       userDate.StoreAssociate.LastName,
			Listing:        &listings,
			Stores:         &storeDetails,
			IsAddSaleEntry: isAddSaleEntry,
			IsAddIncident:  isAddIncident,
			Status:         userDate.Status.Registration.RegistrationRequestStatus,
			Email:          userDate.Login.Email,
			Image:          userDate.StoreAssociate.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.StoreAssociate.MobileNumber.DialCode,
				Number:   userDate.StoreAssociate.MobileNumber.Number,
			},
			PinNumber: userDate.StoreAssociate.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.StoreAssociate.Address.MainOfficeAddress,
				Address:           userDate.StoreAssociate.Address.Address,
				ShortState:        userDate.StoreAssociate.Address.ShortState,
				ZipCode:           userDate.StoreAssociate.Address.ZipCode,
				State:             userDate.StoreAssociate.Address.State,
				City:              userDate.StoreAssociate.Address.City,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "operation":
		operationStoreIds := []primitive.ObjectID{}
		if userDate.Operation != nil {
			operationStoreIds = userDate.Operation.Stores
		}

		storeDetails, err := fetchStoresByIds(operationStoreIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}
		customerRes = customerAuth.CustomerResDto{
			Id:             userDate.Id,
			Role:           userDate.Role,
			Listing:        &listings,
			RoleShortName:  userDate.RoleShortName,
			FirstName:      userDate.Operation.FirstName,
			LastName:       userDate.Operation.LastName,
			Email:          userDate.Login.Email,
			IsAddSaleEntry: isAddSaleEntry,
			IsAddIncident:  isAddIncident,
			Image:          userDate.Operation.Image,
			Status:         userDate.Status.Registration.RegistrationRequestStatus,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.Operation.MobileNumber.DialCode,
				Number:   userDate.Operation.MobileNumber.Number,
			},
			Stores:    &storeDetails,
			PinNumber: userDate.Operation.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.Operation.Address.MainOfficeAddress,
				Address:           userDate.Operation.Address.Address,
				ShortState:        userDate.Operation.Address.ShortState,
				ZipCode:           userDate.Operation.Address.ZipCode,
				State:             userDate.Operation.Address.State,
				City:              userDate.Operation.Address.City,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	default:
		return c.Status(fiber.StatusForbidden).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Invaild Role",
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.LoginCustomerResDto{
		Status:   true,
		Message:  "customer data retrieved successfully",
		Customer: customerRes,
	})
}

func fetchStoresByIds(userStoreIds []primitive.ObjectID) ([]customerAuth.Stores, error) {
	storeColl := database.GetCollection("store")
	userColl := database.GetCollection("user")
	if len(userStoreIds) == 0 {
		return []customerAuth.Stores{}, nil
	}

	cursor, err := storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": userStoreIds}})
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

	dealerMap := make(map[primitive.ObjectID]customerAuth.Dealer)
	if len(dealerIDs) > 0 {
		var dealerEntities []entity.VeryUserEntity
		cursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": dealerIDs}, "status.isDeleted": false})
		if err != nil {
			return nil, err
		}
		defer cursor.Close(ctx)

		if err := cursor.All(ctx, &dealerEntities); err != nil {
			return nil, err
		}

		for _, dealer := range dealerEntities {
			dealerFirstname := ""
			dealerLastname := ""
			if dealer.Dealer != nil {
				dealerFirstname = dealer.Dealer.FirstName
				dealerLastname = dealer.Dealer.LastName
			}

			dealerMap[dealer.Id] = customerAuth.Dealer{
				Id:           dealer.Id,
				FirstName:    dealerFirstname,
				LastName:     dealerLastname,
				IsRegistered: dealer.Status.Registration.IsRegistered,
			}
		}
	}

	// Collect Master Agent IDs
	var masterAgentIDs []primitive.ObjectID
	masterAgentIDMap := make(map[primitive.ObjectID]bool)

	for _, store := range stores {
		if !store.MasterAgent.Id.IsZero() && !masterAgentIDMap[store.MasterAgent.Id] {
			masterAgentIDs = append(masterAgentIDs, store.MasterAgent.Id)
			masterAgentIDMap[store.MasterAgent.Id] = true
		}
	}

	masterAgents := make(map[primitive.ObjectID]customerAuth.MasterAgent)
	if len(masterAgentIDs) > 0 {
		var masterAgentEntities []entity.VeryUserEntity
		cursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": masterAgentIDs}, "status.isDeleted": false})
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
			masterAgents[masterAgent.Id] = customerAuth.MasterAgent{
				Id:           masterAgent.Id,
				FirstName:    masterAgentFirstname,
				LastName:     masterAgentLastname,
				IsRegistered: masterAgent.Status.Registration.IsRegistered,
			}
		}
	}

	// Prepare Store Response
	var dealerStores []customerAuth.Stores
	for _, store := range stores {
		masterAgentData := masterAgents[store.MasterAgent.Id]
		dealerData := dealerMap[store.Dealer.Id]

		dealerStores = append(dealerStores, customerAuth.Stores{
			Id:           store.Id,
			BusinessName: store.BusinessName,
			TspId:        store.TspId,
			Email:        store.StoreEmail,
			Dealer:       dealerData,
			MasterAgent:  masterAgentData,
		})
	}

	return dealerStores, nil
}

func mapPermissions(entityPermissions *[]entity.PermissionsData) *[]customerAuth.Permissions {
	if entityPermissions == nil {
		return nil
	}

	result := make([]customerAuth.Permissions, len(*entityPermissions))
	for i, permission := range *entityPermissions {
		mappedPermissions := make([]customerAuth.PermissionsEntityPart, len(permission.Permissions))
		for j, permEntity := range permission.Permissions {
			var subPermissions []customerAuth.SubPermissions
			if permEntity.SubPermissions != nil {
				subPermissions = make([]customerAuth.SubPermissions, len(*permEntity.SubPermissions))
				for k, subPerm := range *permEntity.SubPermissions {
					subPermissions[k] = customerAuth.SubPermissions{
						Title: subPerm.Title,
						Tag:   subPerm.Tag,
					}
				}
			}

			mappedPermissions[j] = customerAuth.PermissionsEntityPart{
				Title:          permEntity.Title,
				Tag:            permEntity.Tag,
				SubPermissions: &subPermissions,
			}
		}

		result[i] = customerAuth.Permissions{
			ToolName:    permission.ToolName,
			Tool:        permission.Tool,
			Permissions: mappedPermissions,
		}
	}
	return &result
}
