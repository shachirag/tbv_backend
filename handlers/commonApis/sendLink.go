package commonApis

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary send Email link
// @Description send Email link
// @Tags commonApis
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body dealer.SendEmailUserReqDto true "dealer"
// @Produce json
// @Success 200 {object} dealer.SendEmailDealerResDto
// @Router /customerAdmin/common/send-email-link [post]
func SendEmailLink(c *fiber.Ctx) error {
	var (
		data dealer.SendEmailUserReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: "Error parsing request body: " + err.Error(),
		})
	}

	storeIds := []primitive.ObjectID{}
	if data.StoreIds != nil {
		storeIds = *data.StoreIds
	}

	var store entity.VeryNewStoreEntity
	err = database.GetCollection("store").FindOne(ctx, bson.M{"_id": storeIds[0]}).Decode(&store)
	if err != nil {
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: "failed to get store" + err.Error(),
		})
	}

	// tspIDBytes := []byte(strconv.FormatInt(store.TspId, 10))

	encodedEmail := base64.StdEncoding.EncodeToString([]byte(data.Email))
	encodedRole := base64.StdEncoding.EncodeToString([]byte(data.Role))
	encodedMainStore := base64.StdEncoding.EncodeToString([]byte(store.TspId))
	expirationTimestamp := time.Now().UTC().Add(7 * 24 * time.Hour).Unix()
	tokenId := base64.StdEncoding.EncodeToString([]byte(primitive.NewObjectID().Hex()))
	encodedExpiration := base64.StdEncoding.EncodeToString([]byte(strconv.FormatInt(expirationTimestamp, 10)))

	emailLink := fmt.Sprintf("%s?email=%s&role=%s&mainTspId=%s&exp=%s&tokenId=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole, encodedMainStore, encodedExpiration, tokenId)

	districtIds := []primitive.ObjectID{}
	if data.DistrictId != nil {
		districtIds = *data.DistrictId
	}

	number := ""
	if data.ContactNumber != nil {
		number = *data.ContactNumber
	}

	var newEntity entity.VeryUserEntity
	var roleShortName string
	var firstName string
	var lastName string
	userId := primitive.NewObjectID()
	switch data.Role {
	case "districtManager":
		roleShortName = "DM"
		firstName = data.FirstName
		lastName = data.LastName
		roleShortName = "DM"
		newEntity = entity.VeryUserEntity{
			Id:   userId,
			Role: "districtManager",
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					IsRegistered: false,
				},
			},
			Login: entity.Login{
				Email: data.Email,
			},
			DistrictManager: &entity.DistrictManagerRoleEntity{
				// ContactEmails: []string{data.Email},
				FirstName: data.FirstName,
				Stores:    storeIds,
				Email:     data.Email,
				Districts: districtIds,
				LastName:  data.LastName,
				MobileNumber: entity.MobileNumber{
					DialCode: "",
					Number:   number,
				},
			},
			RoleShortName: roleShortName,
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
			Permissions:   mapPermissions(data.Perimssions),
		}

	case "storeManager":
		roleShortName = "RSM"
		firstName = data.FirstName
		lastName = data.LastName
		newEntity = entity.VeryUserEntity{
			Id:            userId,
			Role:          "storeManager",
			RoleShortName: roleShortName,
			Login: entity.Login{
				Email: data.Email,
			},
			StoreManager: &entity.StoreManagerRoleEntity{
				FirstName: data.FirstName,
				Stores:    storeIds,
				Email:     data.Email,
				MobileNumber: entity.MobileNumber{
					DialCode: "",
					Number:   number,
				},
				// DealerId:         (*primitive.ObjectID)(user.Id),
				LastName: data.LastName,
				// DistrictManagers: &[]primitive.ObjectID{roleId},
			},
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Permissions: mapPermissions(data.Perimssions),
		}
	case "storeAssistantManager":
		roleShortName = "RAM"
		firstName = data.FirstName
		lastName = data.LastName
		newEntity = entity.VeryUserEntity{
			Id:   userId,
			Role: "storeAssistantManager",
			Login: entity.Login{
				Email: data.Email,
			},
			RoleShortName: roleShortName,
			StoreAssistantManager: &entity.StoreAssistantManagerRoleEntity{
				// ContactEmails:  []string{data.Email},
				FirstName: data.FirstName,
				LastName:  data.LastName,
				MobileNumber: entity.MobileNumber{
					DialCode: "",
					Number:   number,
				},
				Stores: storeIds,
				Email:  data.Email,
				// ContactNumbers: []string{number},
			},
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Permissions: mapPermissions(data.Perimssions),
		}
	case "storeAssociate":
		roleShortName = "RSA"
		firstName = data.FirstName
		lastName = data.LastName
		newEntity = entity.VeryUserEntity{
			Id:   userId,
			Role: "storeAssociate",
			Login: entity.Login{
				Email: data.Email,
			},
			StoreAssociate: &entity.StoreAssociateRoleEntity{
				// ContactEmails:  []string{data.Email},
				FirstName: data.FirstName,
				LastName:  data.LastName,
				MobileNumber: entity.MobileNumber{
					DialCode: "",
					Number:   number,
				},
				Stores: storeIds,
				Email:  data.Email,
				// ContactNumbers: []string{number},
			},
			RoleShortName: roleShortName,
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
			Permissions:   mapPermissions(data.Perimssions),
		}
	case "operation":
		roleShortName = "OPS"
		firstName = data.FirstName
		lastName = data.LastName
		newEntity = entity.VeryUserEntity{
			Id:   userId,
			Role: "operation",
			Login: entity.Login{
				Email: data.Email,
			},
			RoleShortName: roleShortName,
			Operation: &entity.OperationRoleEntity{
				// ContactEmails:  []string{data.Email},
				FirstName: data.FirstName,
				Stores:    storeIds,
				MobileNumber: entity.MobileNumber{
					DialCode: "",
					Number:   number,
				},
				Email:    data.Email,
				LastName: data.LastName,
				// ContactNumbers: []string{number},
			},
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Permissions: mapPermissions(data.Perimssions),
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: "Invalid Role",
		})
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		countFilter := bson.M{
			"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
			"status.isDeleted": false,
			"status.isBlocked": false,
			"status.registration.registrationRequestStatus": "accepted",
		}

		userCounts, err := database.GetCollection("user").CountDocuments(sessCtx, countFilter)
		if err != nil {
			return nil, err
		}

		if userCounts > 0 {
			return nil, errors.New("email is already in use")
		}

		filter := bson.M{
			"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
			"status.isDeleted": false,
			"status.isBlocked": false,
		}
		var existingUser any
		err = database.GetCollection("user").FindOne(sessCtx, filter).Decode(&existingUser)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				_, insertErr := database.GetCollection("user").InsertOne(sessCtx, newEntity)
				if insertErr != nil {
					return nil, err
				}
			} else {
				return nil, err
			}
		}

		return nil, nil
	}
	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	sendErr := utils.SendInvitationUrlEmail(data.Email, firstName+""+lastName, emailLink)
	if sendErr != nil {
		return c.Status(500).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + sendErr.Error(),
		})
	}

	// _, sendErr := utils.SendEmail(data.Email, emailLink)
	// if sendErr != nil {
	// 	return c.Status(500).JSON(dealer.SendEmailDealerResDto{
	// 		Status:  false,
	// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
	// 	})
	// }

	return c.Status(200).JSON(dealer.SendEmailDealerResDto{
		Status:  true,
		Message: "Successfully sent email.",
		Url:     emailLink,
	})
}

func mapPermissions(entityPermissions *[]dealer.Permissions) *[]entity.PermissionsData {
	if entityPermissions == nil {
		return nil
	}

	result := make([]entity.PermissionsData, 0, len(*entityPermissions))

	for _, permission := range *entityPermissions {
		var mappedPermissions []entity.PermissionsEntityPart

		for _, permEntity := range permission.Permissions {
			var subPermissions []entity.SubPermissions
			if permEntity.SubPermissions != nil {
				for _, subPerm := range *permEntity.SubPermissions {
					subPermissions = append(subPermissions, entity.SubPermissions{
						Title: subPerm.Title,
						Tag:   subPerm.Tag,
					})
				}
			}

			mappedPermissions = append(mappedPermissions, entity.PermissionsEntityPart{
				Title:          permEntity.Title,
				Tag:            permEntity.Tag,
				SubPermissions: &subPermissions,
			})
		}

		result = append(result, entity.PermissionsData{
			ToolName:    permission.ToolName,
			Tool:        permission.Tool,
			Permissions: mappedPermissions,
		})
	}

	return &result
}
