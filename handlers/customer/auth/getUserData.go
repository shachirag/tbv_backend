package auth

import (
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	middleware "tbvAssistant/dto/middleware"

	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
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
			Image:         userDate.Admin.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.Admin.MobileNumber.DialCode,
				Number:   userDate.Admin.MobileNumber.Number,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "dealer":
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
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.Dealer.MobileNumber.DialCode,
				Number:   userDate.Dealer.MobileNumber.Number,
			},
			PinNumber: userDate.Dealer.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.Dealer.Address.MainOfficeAddress,
				Address:           userDate.Dealer.Address.Address,
				ZipCode:           userDate.Dealer.Address.ZipCode,
				State:             userDate.Dealer.Address.State,
				City:              userDate.Dealer.Address.City,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "masterAgent":
		customerRes = customerAuth.CustomerResDto{
			Id:            userDate.Id,
			Role:          userDate.Role,
			Listing:       &listings,
			Domain:        &userDate.MasterAgent.Domain,
			RoleShortName: userDate.RoleShortName,
			FirstName:     userDate.MasterAgent.FirstName,
			LastName:      userDate.MasterAgent.LastName,
			Email:         userDate.Login.Email,
			Landline:      &userDate.MasterAgent.Landline,
			Status:        userDate.Status.Registration.RegistrationRequestStatus,
			Image:         userDate.MasterAgent.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.MasterAgent.MobileNumber.DialCode,
				Number:   userDate.MasterAgent.MobileNumber.Number,
			},
			PinNumber: userDate.MasterAgent.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.MasterAgent.Address.MainOfficeAddress,
				Address:           userDate.MasterAgent.Address.Address,
				ZipCode:           userDate.MasterAgent.Address.ZipCode,
				State:             userDate.MasterAgent.Address.State,
				City:              userDate.MasterAgent.Address.City,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "districtManager":
		customerRes = customerAuth.CustomerResDto{
			Id:            userDate.Id,
			Role:          userDate.Role,
			RoleShortName: userDate.RoleShortName,
			Listing:       &listings,
			FirstName:     userDate.DistrictManager.FirstName,
			LastName:      userDate.DistrictManager.LastName,
			Status:        userDate.Status.Registration.RegistrationRequestStatus,
			Email:         userDate.Login.Email,
			Image:         userDate.DistrictManager.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.DistrictManager.MobileNumber.DialCode,
				Number:   userDate.DistrictManager.MobileNumber.Number,
			},
			PinNumber: userDate.DistrictManager.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.DistrictManager.Address.MainOfficeAddress,
				Address:           userDate.DistrictManager.Address.Address,
				ZipCode:           userDate.DistrictManager.Address.ZipCode,
				State:             userDate.DistrictManager.Address.State,
				City:              userDate.DistrictManager.Address.City,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "storeManager":
		customerRes = customerAuth.CustomerResDto{
			Id:            userDate.Id,
			Role:          userDate.Role,
			RoleShortName: userDate.RoleShortName,
			FirstName:     userDate.StoreManager.FirstName,
			LastName:      userDate.StoreManager.LastName,
			Email:         userDate.Login.Email,
			Status:        userDate.Status.Registration.RegistrationRequestStatus,
			Image:         userDate.StoreManager.Image,
			Listing:       &listings,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.StoreManager.MobileNumber.DialCode,
				Number:   userDate.StoreManager.MobileNumber.Number,
			},
			PinNumber: userDate.StoreManager.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.StoreManager.Address.MainOfficeAddress,
				Address:           userDate.StoreManager.Address.Address,
				ZipCode:           userDate.StoreManager.Address.ZipCode,
				State:             userDate.StoreManager.Address.State,
				City:              userDate.StoreManager.Address.City,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "storeAssistantManager":
		customerRes = customerAuth.CustomerResDto{
			Id:            userDate.Id,
			Role:          userDate.Role,
			RoleShortName: userDate.RoleShortName,
			FirstName:     userDate.StoreAssistantManager.FirstName,
			LastName:      userDate.StoreAssistantManager.LastName,
			Email:         userDate.Login.Email,
			Image:         userDate.StoreAssistantManager.Image,
			Listing:       &listings,
			Status:        userDate.Status.Registration.RegistrationRequestStatus,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.StoreAssistantManager.MobileNumber.DialCode,
				Number:   userDate.StoreAssistantManager.MobileNumber.Number,
			},
			PinNumber: userDate.StoreAssistantManager.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.StoreAssistantManager.Address.MainOfficeAddress,
				Address:           userDate.StoreAssistantManager.Address.Address,
				ZipCode:           userDate.StoreAssistantManager.Address.ZipCode,
				State:             userDate.StoreAssistantManager.Address.State,
				City:              userDate.StoreAssistantManager.Address.City,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "storeAssociate":
		customerRes = customerAuth.CustomerResDto{
			Id:            userDate.Id,
			Role:          userDate.Role,
			RoleShortName: userDate.RoleShortName,
			FirstName:     userDate.StoreAssociate.FirstName,
			LastName:      userDate.StoreAssociate.LastName,
			Listing:       &listings,
			Status:        userDate.Status.Registration.RegistrationRequestStatus,
			Email:         userDate.Login.Email,
			Image:         userDate.StoreAssociate.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.StoreAssociate.MobileNumber.DialCode,
				Number:   userDate.StoreAssociate.MobileNumber.Number,
			},
			PinNumber: userDate.StoreAssociate.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.StoreAssociate.Address.MainOfficeAddress,
				Address:           userDate.StoreAssociate.Address.Address,
				ZipCode:           userDate.StoreAssociate.Address.ZipCode,
				State:             userDate.StoreAssociate.Address.State,
				City:              userDate.StoreAssociate.Address.City,
			},
			Permissions: mapPermissions(userDate.Permissions),
		}
	case "operation":
		customerRes = customerAuth.CustomerResDto{
			Id:            userDate.Id,
			Role:          userDate.Role,
			Listing:       &listings,
			RoleShortName: userDate.RoleShortName,
			FirstName:     userDate.Operation.FirstName,
			LastName:      userDate.Operation.LastName,
			Email:         userDate.Login.Email,
			Image:         userDate.Operation.Image,
			Status:        userDate.Status.Registration.RegistrationRequestStatus,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: userDate.Operation.MobileNumber.DialCode,
				Number:   userDate.Operation.MobileNumber.Number,
			},
			PinNumber: userDate.Operation.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: userDate.Operation.Address.MainOfficeAddress,
				Address:           userDate.Operation.Address.Address,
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
