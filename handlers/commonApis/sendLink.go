package commonApis

// import (
// 	"encoding/base64"
// 	"errors"
// 	"fmt"
// 	"os"
// 	"tbvAssistant/database"
// 	"tbvAssistant/dto/admin/dealer"
// 	"tbvAssistant/entity"
// 	"tbvAssistant/utils"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// )

// // @Summary send Email link
// // @Description send Email link
// // @Tags commonApis
// // @Accept multipart/form-data
// //
// //	@Param Authorization header	string true	"Authentication header"
// //
// // @Param admin body dealer.SendEmailUserReqDto true "dealer"
// // @Produce json
// // @Success 200 {object} dealer.SendEmailDealerResDto
// // @Router /customerAdmin/common/send-email-link [post]
// func SendEmailLink(c *fiber.Ctx) error {
// 	var (
// 		data dealer.SendEmailUserReqDto
// 	)

// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
// 			Status:  false,
// 			Message: "Error parsing request body: " + err.Error(),
// 		})
// 	}

// 	encodedEmail := base64.StdEncoding.EncodeToString([]byte(data.Email))
// 	encodedRole := base64.StdEncoding.EncodeToString([]byte(data.Role))
// 	emailLink := fmt.Sprintf("%s?email=%s&role=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole)

// 	var districtStores []entity.DistrictStores
// 	if data.Districts != nil {
// 		for _, district := range *data.Districts {
// 			districtStores = append(districtStores, entity.DistrictStores{
// 				Id:       district.Id,
// 				StoreIds: district.StoreIds,
// 			})
// 		}
// 	}

// 	storeIds := []primitive.ObjectID{}
// 	if data.StoreIds != nil {
// 		storeIds = *data.StoreIds
// 	}

// 	number := ""
// 	if data.ContactNumber != nil {
// 		number = *data.ContactNumber
// 	}

// 	var newEntity entity.VeryUserEntity
// 	var roleShortName string
// 	userId := primitive.NewObjectID()
// 	switch data.Role {
// 	case "districtManager":
// 		roleShortName = "DM"
// 		newEntity = entity.VeryUserEntity{
// 			Id:     userId,
// 			Role:   "districtManager",
// 			Stores: &storeIds,
// 			Status: entity.Status{
// 				IsDeleted: false,
// 				IsBlocked: false,
// 				Registration: entity.Registration{
// 					IsRegistered: false,
// 				},
// 			},
// 			DistrictManager: &entity.DistrictManagerRoleEntity{
// 				ContactEmails: []string{data.Email},
// 				FirstName:     data.FirstName,
// 				LastName:      data.LastName,
// 			},
// 			RoleShortName:  roleShortName,
// 			DistrictStores: &districtStores,
// 			CreatedAt:      time.Now().UTC(),
// 			UpdatedAt:      time.Now().UTC(),
// 			Permissions:    mapPermissions(data.Perimssions),
// 		}
// 	case "storeManager":
// 		roleShortName = "RSM"
// 		newEntity = entity.VeryUserEntity{
// 			Id:            userId,
// 			Role:          "storeManager",
// 			Stores:        &storeIds,
// 			RoleShortName: roleShortName,
// 			Status: entity.Status{
// 				IsDeleted: false,
// 				IsBlocked: false,
// 				Registration: entity.Registration{
// 					IsRegistered: false,
// 				},
// 			},
// 			StoreManager: &entity.StoreManagerRoleEntity{
// 				ContactEmails:  []string{data.Email},
// 				FirstName:      data.FirstName,
// 				LastName:       data.LastName,
// 				ContactNumbers: []string{number},
// 			},
// 			CreatedAt:   time.Now().UTC(),
// 			UpdatedAt:   time.Now().UTC(),
// 			Permissions: mapPermissions(data.Perimssions),
// 		}
// 	case "storeAssistantManager":
// 		roleShortName = "RAM"
// 		newEntity = entity.VeryUserEntity{
// 			Id:            userId,
// 			Role:          "storeAssistantManager",
// 			Stores:        &storeIds,
// 			RoleShortName: roleShortName,
// 			StoreAssistantManager: &entity.StoreAssistantManagerRoleEntity{
// 				ContactEmails:  []string{data.Email},
// 				FirstName:      data.FirstName,
// 				LastName:       data.LastName,
// 				ContactNumbers: []string{number},
// 			},
// 			CreatedAt:   time.Now().UTC(),
// 			UpdatedAt:   time.Now().UTC(),
// 			Permissions: mapPermissions(data.Perimssions),
// 		}
// 	case "storeAssociate":
// 		roleShortName = "RSA"
// 		newEntity = entity.VeryUserEntity{
// 			Id:     userId,
// 			Role:   "storeAssociate",
// 			Stores: &storeIds,
// 			StoreAssociate: &entity.StoreAssociateRoleEntity{
// 				ContactEmails:  []string{data.Email},
// 				FirstName:      data.FirstName,
// 				LastName:       data.LastName,
// 				ContactNumbers: []string{number},
// 			},
// 			RoleShortName: roleShortName,
// 			CreatedAt:     time.Now().UTC(),
// 			UpdatedAt:     time.Now().UTC(),
// 			Permissions:   mapPermissions(data.Perimssions),
// 		}
// 	case "operation":
// 		roleShortName = "OPS"
// 		newEntity = entity.VeryUserEntity{
// 			Id:            userId,
// 			Role:          "operation",
// 			Stores:        &storeIds,
// 			RoleShortName: roleShortName,
// 			Operation: &entity.OperationRoleEntity{
// 				ContactEmails:  []string{data.Email},
// 				FirstName:      data.FirstName,
// 				LastName:       data.LastName,
// 				ContactNumbers: []string{number},
// 			},
// 			CreatedAt:   time.Now().UTC(),
// 			UpdatedAt:   time.Now().UTC(),
// 			Permissions: mapPermissions(data.Perimssions),
// 		}
// 	default:
// 		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
// 			Status:  false,
// 			Message: "Invalid Role",
// 		})
// 	}

// 	session, err := database.GetMongoClient().StartSession()
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
// 			Status:  false,
// 			Message: "Failed to start session",
// 		})
// 	}
// 	defer session.EndSession(ctx)

// 	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

// 		countFilter := bson.M{
// 			"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
// 			"status.isDeleted": false,
// 			"status.isBlocked": false,
// 			"status.registration.registrationRequestStatus": "accepted",
// 		}

// 		userCounts, err := database.GetCollection("user").CountDocuments(sessCtx, countFilter)
// 		if err != nil {
// 			return nil, err
// 		}

// 		if userCounts > 0 {
// 			return nil, errors.New("email is already in use")
// 		}

// 		filter := bson.M{
// 			"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
// 			"status.isDeleted": false,
// 			"status.isBlocked": false,
// 		}
// 		var existingUser interface{}
// 		err = database.GetCollection("user").FindOne(sessCtx, filter).Decode(&existingUser)
// 		if err != nil {
// 			if err == mongo.ErrNoDocuments {
// 				_, insertErr := database.GetCollection("user").InsertOne(sessCtx, newEntity)
// 				if insertErr != nil {
// 					return nil, err
// 				}
// 			} else {
// 				return nil, err
// 			}
// 		}

// 		return nil, nil
// 	}
// 	_, err = session.WithTransaction(ctx, callback)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	// sendErr := utils.SendInvitationUrlEmail(data.Email, emailLink)
// 	// if sendErr != nil {
// 	// 	return c.Status(500).JSON(customerAuth.CustomerResponseDto{
// 	// 		Status:  false,
// 	// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
// 	// 	})
// 	// }

// 	_, sendErr := utils.SendEmail(data.Email, emailLink)
// 	if sendErr != nil {
// 		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
// 			Status:  false,
// 			Message: "Internal server error, while sending email: " + sendErr.Error(),
// 		})
// 	}

// 	return c.Status(200).JSON(dealer.SendEmailDealerResDto{
// 		Status:  true,
// 		Message: "Successfully sent email.",
// 		Url:     emailLink,
// 	})
// }

// func mapPermissions(entityPermissions *[]dealer.Permissions) *[]entity.PermissionsData {
// 	if entityPermissions == nil {
// 		return nil
// 	}

// 	result := make([]entity.PermissionsData, len(*entityPermissions))
// 	for i, permission := range *entityPermissions {
// 		result[i] = entity.PermissionsData{
// 			ToolName:    permission.ToolName,
// 			Tool:        permission.Tool,
// 			Permissions: permission.Permissions,
// 		}
// 	}
// 	return &result
// }

// // func mapPermissions(input *dealer.Permissions) *entity.Permissions {
// // 	if input == nil {
// // 		return nil
// // 	}

// // 	var calculatorPermissions []entity.CalculatorPermissions
// // 	for _, permission := range input.Calculator {
// // 		calculatorPermissions = append(calculatorPermissions, entity.CalculatorPermissions{
// // 			CalculatorPerm: permission.Calculator,
// // 			Sheets:         mapSheetsDataDetailReq(permission.Sheets),
// // 		})
// // 	}

// // 	return &entity.Permissions{
// // 		IncidentReport: input.IncidentReport,
// // 		Sales:          input.Sales,
// // 		Calculator:     calculatorPermissions,
// // 	}

// // }

// // func mapSheetsDataDetailReq(input *[]dealer.SheetsData) *[]entity.SheetsData {
// // 	if input == nil {
// // 		return nil
// // 	}

// // 	result := make([]entity.SheetsData, len(*input))
// // 	for i, sheet := range *input {
// // 		result[i] = entity.SheetsData{
// // 			SheetNumber: sheet.SheetNumber,
// // 			SheetId:     sheet.SheetId,
// // 		}
// // 	}
// // 	return &result
// // }

// // func mapSheetsData(input *[]dealer.SheetsData) *[]entity.SheetsData {
// // 	if input == nil {
// // 		return nil
// // 	}

// // 	result := make([]entity.SheetsData, len(*input))
// // 	for i, sheet := range *input {
// // 		result[i] = entity.SheetsData{
// // 			SheetNumber: sheet.SheetNumber,
// // 			SheetId:     sheet.SheetId,
// // 		}
// // 	}
// // 	return &result
// // }
