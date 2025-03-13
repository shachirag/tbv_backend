package auth

import (
	"os"
	"strings"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Login customer
// @Description Login customer
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.LoginCustomerReqDto true "login customer"
// @Produce json
// @Success 200 {object} customerAuth.LoginCustomerResDto
// @Router /customerAdmin/login [post]
func LoginCustomer(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("user")
		data         customerAuth.LoginCustomerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)
	var selectedEntity entity.VeryUserEntity
	filter := bson.M{
		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
		// "status.registration.registrationRequestStatus": bson.M{"$in": []string{"accepted", "pending"}},
	}

	err = customerColl.FindOne(ctx, filter).Decode(&selectedEntity)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Invalid Email or Password",
			})
		}
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Invalid credentials or user not found",
		})
	}

	if selectedEntity.Status.IsBlocked {
		return c.Status(fiber.StatusForbidden).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Admin blocked this user",
		})
	}

	err = bcrypt.CompareHashAndPassword([]byte(selectedEntity.Login.Password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Invalid credentials",
		})
	}

	inboxFilter := bson.M{
		"userId": selectedEntity.Id,
		"status": "pending",
	}

	inboxUpdate := bson.M{
		"$set": bson.M{
			"updatedAt": time.Now().UTC(),
		},
	}

	_, _ = database.GetCollection("inbox").UpdateOne(ctx, inboxFilter, inboxUpdate)

	_secret := os.Getenv("JWT_SECRET_KEY")
	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"email": smallEmail,
		"aud":   os.Getenv("MONGODB_APP_SERVICE_ID"),
		"exp":   time.Now().Add(month * 6).Unix(),
		"role":  selectedEntity.Role,
		"sub":   selectedEntity.Id,
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Token is not valid: " + err.Error(),
		})
	}

	var registrationRequestStatus string
	if selectedEntity.Status.Registration.RegistrationRequestStatus != nil {
		registrationRequestStatus = *selectedEntity.Status.Registration.RegistrationRequestStatus
	} else {
		registrationRequestStatus = "pending"
	}

	var customerRes customerAuth.CustomerResDto
	switch selectedEntity.Role {
	case "admin":
		customerRes = customerAuth.CustomerResDto{
			Id:            selectedEntity.Id,
			Status:        &registrationRequestStatus,
			Role:          selectedEntity.Role,
			RoleShortName: selectedEntity.RoleShortName,
			FirstName:     selectedEntity.Admin.FirstName,
			LastName:      selectedEntity.Admin.LastName,
			Email:         selectedEntity.Login.Email,
			Image:         selectedEntity.Admin.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: selectedEntity.Admin.MobileNumber.DialCode,
				Number:   selectedEntity.Admin.MobileNumber.Number,
			},
			Permissions: mapPermissions(selectedEntity.Permissions),
		}
	case "dealer":
		customerRes = customerAuth.CustomerResDto{
			Id:            selectedEntity.Id,
			Role:          selectedEntity.Role,
			RoleShortName: selectedEntity.RoleShortName,
			FirstName:     selectedEntity.Dealer.FirstName,
			LastName:      selectedEntity.Dealer.LastName,
			Email:         selectedEntity.Login.Email,
			Image:         selectedEntity.Dealer.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: selectedEntity.Dealer.MobileNumber.DialCode,
				Number:   selectedEntity.Dealer.MobileNumber.Number,
			},
			Status:    &registrationRequestStatus,
			PinNumber: selectedEntity.Dealer.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: selectedEntity.Dealer.Address.MainOfficeAddress,
				Address:           selectedEntity.Dealer.Address.Address,
				ZipCode:           selectedEntity.Dealer.Address.ZipCode,
				State:             selectedEntity.Dealer.Address.State,
				ShortState:        selectedEntity.Dealer.Address.ShortState,
				City:              selectedEntity.Dealer.Address.City,
			},
			Permissions: mapPermissions(selectedEntity.Permissions),
		}
	case "masterAgent":
		customerRes = customerAuth.CustomerResDto{
			Id:            selectedEntity.Id,
			Role:          selectedEntity.Role,
			RoleShortName: selectedEntity.RoleShortName,
			FirstName:     selectedEntity.MasterAgent.FirstName,
			LastName:      selectedEntity.MasterAgent.LastName,
			Domain:        &selectedEntity.MasterAgent.Domain,
			Email:         selectedEntity.Login.Email,
			Landline:      &selectedEntity.MasterAgent.Landline,
			Image:         selectedEntity.MasterAgent.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: selectedEntity.MasterAgent.MobileNumber.DialCode,
				Number:   selectedEntity.MasterAgent.MobileNumber.Number,
			},
			IsMasterAgentAutoApprovaluest: &selectedEntity.MasterAgent.IsApprovalReqIsMasterAgentAutoApprovaluest,
			Status:                        &registrationRequestStatus,
			PinNumber:                     selectedEntity.MasterAgent.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: selectedEntity.MasterAgent.Address.MainOfficeAddress,
				Address:           selectedEntity.MasterAgent.Address.Address,
				ZipCode:           selectedEntity.MasterAgent.Address.ZipCode,
				State:             selectedEntity.MasterAgent.Address.State,
				City:              selectedEntity.MasterAgent.Address.City,
				ShortState:        selectedEntity.MasterAgent.Address.ShortState,
			},
			Permissions: mapPermissions(selectedEntity.Permissions),
		}
	case "masterAgentRepresentative":
		customerRes = customerAuth.CustomerResDto{
			Id:            selectedEntity.Id,
			Role:          selectedEntity.Role,
			RoleShortName: selectedEntity.RoleShortName,
			FirstName:     selectedEntity.MasterAgentRepresentative.FirstName,
			LastName:      selectedEntity.MasterAgentRepresentative.LastName,
			Domain:        &selectedEntity.MasterAgentRepresentative.Domain,
			Email:         selectedEntity.Login.Email,
			Image:         selectedEntity.MasterAgentRepresentative.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: selectedEntity.MasterAgentRepresentative.MobileNumber.DialCode,
				Number:   selectedEntity.MasterAgentRepresentative.MobileNumber.Number,
			},
			Position:    &selectedEntity.MasterAgentRepresentative.Position,
			Status:      &registrationRequestStatus,
			Permissions: mapPermissions(selectedEntity.Permissions),
		}
	case "districtManager":
		customerRes = customerAuth.CustomerResDto{
			Id:            selectedEntity.Id,
			Role:          selectedEntity.Role,
			RoleShortName: selectedEntity.RoleShortName,
			FirstName:     selectedEntity.DistrictManager.FirstName,
			LastName:      selectedEntity.DistrictManager.LastName,
			Email:         selectedEntity.Login.Email,
			Status:        &registrationRequestStatus,
			Image:         selectedEntity.DistrictManager.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: selectedEntity.DistrictManager.MobileNumber.DialCode,
				Number:   selectedEntity.DistrictManager.MobileNumber.Number,
			},
			PinNumber: selectedEntity.DistrictManager.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: selectedEntity.DistrictManager.Address.MainOfficeAddress,
				Address:           selectedEntity.DistrictManager.Address.Address,
				ZipCode:           selectedEntity.DistrictManager.Address.ZipCode,
				State:             selectedEntity.DistrictManager.Address.State,
				ShortState:        selectedEntity.DistrictManager.Address.ShortState,
				City:              selectedEntity.DistrictManager.Address.City,
			},
			Permissions: mapPermissions(selectedEntity.Permissions),
		}
	case "storeManager":
		customerRes = customerAuth.CustomerResDto{
			Id:            selectedEntity.Id,
			Role:          selectedEntity.Role,
			RoleShortName: selectedEntity.RoleShortName,
			FirstName:     selectedEntity.StoreManager.FirstName,
			LastName:      selectedEntity.StoreManager.LastName,
			Email:         selectedEntity.Login.Email,
			Status:        &registrationRequestStatus,
			Image:         selectedEntity.StoreManager.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: selectedEntity.StoreManager.MobileNumber.DialCode,
				Number:   selectedEntity.StoreManager.MobileNumber.Number,
			},
			PinNumber: selectedEntity.StoreManager.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: selectedEntity.StoreManager.Address.MainOfficeAddress,
				Address:           selectedEntity.StoreManager.Address.Address,
				ZipCode:           selectedEntity.StoreManager.Address.ZipCode,
				State:             selectedEntity.StoreManager.Address.State,
				ShortState:        selectedEntity.StoreManager.Address.ShortState,
				City:              selectedEntity.StoreManager.Address.City,
			},
			Permissions: mapPermissions(selectedEntity.Permissions),
		}
	case "storeAssistantManager":
		customerRes = customerAuth.CustomerResDto{
			Id:            selectedEntity.Id,
			Role:          selectedEntity.Role,
			RoleShortName: selectedEntity.RoleShortName,
			FirstName:     selectedEntity.StoreAssistantManager.FirstName,
			LastName:      selectedEntity.StoreAssistantManager.LastName,
			Email:         selectedEntity.Login.Email,
			Image:         selectedEntity.StoreAssistantManager.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: selectedEntity.StoreAssistantManager.MobileNumber.DialCode,
				Number:   selectedEntity.StoreAssistantManager.MobileNumber.Number,
			},
			Status:    &registrationRequestStatus,
			PinNumber: selectedEntity.StoreAssistantManager.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: selectedEntity.StoreAssistantManager.Address.MainOfficeAddress,
				Address:           selectedEntity.StoreAssistantManager.Address.Address,
				ZipCode:           selectedEntity.StoreAssistantManager.Address.ZipCode,
				State:             selectedEntity.StoreAssistantManager.Address.State,
				ShortState:        selectedEntity.StoreAssistantManager.Address.ShortState,
				City:              selectedEntity.StoreAssistantManager.Address.City,
			},
			Permissions: mapPermissions(selectedEntity.Permissions),
		}
	case "storeAssociate":
		customerRes = customerAuth.CustomerResDto{
			Id:            selectedEntity.Id,
			Role:          selectedEntity.Role,
			RoleShortName: selectedEntity.RoleShortName,
			FirstName:     selectedEntity.StoreAssociate.FirstName,
			LastName:      selectedEntity.StoreAssociate.LastName,
			Status:        &registrationRequestStatus,
			Email:         selectedEntity.Login.Email,
			Image:         selectedEntity.StoreAssociate.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: selectedEntity.StoreAssociate.MobileNumber.DialCode,
				Number:   selectedEntity.StoreAssociate.MobileNumber.Number,
			},
			PinNumber: selectedEntity.StoreAssociate.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: selectedEntity.StoreAssociate.Address.MainOfficeAddress,
				Address:           selectedEntity.StoreAssociate.Address.Address,
				ZipCode:           selectedEntity.StoreAssociate.Address.ZipCode,
				State:             selectedEntity.StoreAssociate.Address.State,
				ShortState:        selectedEntity.StoreAssociate.Address.ShortState,
				City:              selectedEntity.StoreAssociate.Address.City,
			},
			Permissions: mapPermissions(selectedEntity.Permissions),
		}
	case "operation":
		customerRes = customerAuth.CustomerResDto{
			Id:            selectedEntity.Id,
			Role:          selectedEntity.Role,
			RoleShortName: selectedEntity.RoleShortName,
			FirstName:     selectedEntity.Operation.FirstName,
			LastName:      selectedEntity.Operation.LastName,
			Email:         selectedEntity.Login.Email,
			Status:        &registrationRequestStatus,
			Image:         selectedEntity.Operation.Image,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: selectedEntity.Operation.MobileNumber.DialCode,
				Number:   selectedEntity.Operation.MobileNumber.Number,
			},
			PinNumber: selectedEntity.Operation.PinNumber,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: selectedEntity.Operation.Address.MainOfficeAddress,
				Address:           selectedEntity.Operation.Address.Address,
				ZipCode:           selectedEntity.Operation.Address.ZipCode,
				State:             selectedEntity.Operation.Address.State,
				ShortState:        selectedEntity.Operation.Address.ShortState,
				City:              selectedEntity.Operation.Address.City,
			},
			Permissions: mapPermissions(selectedEntity.Permissions),
		}
	default:
		return c.Status(fiber.StatusForbidden).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Invaild Role",
		})
	}

	return c.Status(200).JSON(customerAuth.LoginCustomerResDto{
		Status:   true,
		Message:  "Successfully logged in.",
		Customer: customerRes,
		Token:    _token,
	})
}

// func mapSheetsDataDetail(input *[]entity.SheetsData) *[]customerAuth.SheetsData {
// 	if input == nil {
// 		return nil
// 	}

// 	result := make([]customerAuth.SheetsData, len(*input))
// 	for i, sheet := range *input {
// 		result[i] = customerAuth.SheetsData{
// 			SheetNumber: sheet.SheetNumber,
// 			SheetId:     sheet.SheetId,
// 		}
// 	}
// 	return &result
// }

// func mapSheetsData(input *[]entity.SheetsData) *[]customerAuth.SheetsData {
// 	if input == nil {
// 		return nil
// 	}

// 	result := make([]customerAuth.SheetsData, len(*input))
// 	for i, sheet := range *input {
// 		result[i] = customerAuth.SheetsData{
// 			SheetNumber: sheet.SheetNumber,
// 			SheetId:     sheet.SheetId,
// 		}
// 	}
// 	return &result
// }
