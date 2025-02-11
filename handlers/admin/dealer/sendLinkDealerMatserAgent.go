package dealer

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/dealer"
	customerAuth "tbvAssistant/dto/customer/auth"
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
// @Tags admin
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body dealer.SendEmailDealerReqDto true "dealer"
// @Produce json
// @Success 200 {object} dealer.SendEmailDealerResDto
// @Router /customerAdmin/common/send-email-link [post]
func SendEmailLinkDealerAndMasterAgent(c *fiber.Ctx) error {
	var (
		data dealer.SendEmailDealerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: "Error parsing request body: " + err.Error(),
		})
	}

	userFilter := bson.M{
		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
		"status.registration.registrationRequestStatus": "accepted",
	}

	counts, err := database.GetCollection("user").CountDocuments(ctx, userFilter)
	if err != nil {
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: "failed to count users: " + err.Error(),
		})
	}

	if counts > 0 {
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: fmt.Sprintf("this %s is already added", data.Role),
		})
	}

	encodedEmail := base64.StdEncoding.EncodeToString([]byte(data.Email))
	encodedRole := base64.StdEncoding.EncodeToString([]byte(data.Role))
	emailLink := fmt.Sprintf("%s?email=%s&role=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole)

	var newEntity entity.VeryUserEntity
	var roleShortName string
	userId := primitive.NewObjectID()
	switch data.Role {
	case "dealer":
		defaultPermissions := entity.Permissions{
			IncidentReport: []string{"create", "update", "view", "delete", "export"},
			Sales:          []string{"create", "update", "view", "delete"},
		}
		roleShortName = "DLA"
		newEntity = entity.VeryUserEntity{
			Id:   userId,
			Role: "dealer",
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					IsRegistered: false,
				},
			},
			Dealer: &entity.DealerRoleEntity{
				ContactEmails: []string{data.Email},
			},
			RoleShortName: roleShortName,
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
			Permissions:   &defaultPermissions,
		}
	case "masterAgent":
		defaultPermissions := entity.Permissions{
			IncidentReport: []string{"view"},
			Sales:          []string{"view"},
		}
		roleShortName = "MA"
		newEntity = entity.VeryUserEntity{
			Id:            userId,
			Role:          "masterAgent",
			RoleShortName: roleShortName,
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					IsRegistered: false,
				},
			},
			StoreManager: &entity.StoreManagerRoleEntity{
				ContactEmails: []string{data.Email},
			},
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Permissions: &defaultPermissions,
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

		filter := bson.M{
			"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
			"status.isDeleted": false,
			"status.isBlocked": false,
		}
		var existingUser interface{}
		err = database.GetCollection("user").FindOne(sessCtx, filter).Decode(&existingUser)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				_, insertErr := database.GetCollection("user").InsertOne(sessCtx, newEntity)
				if insertErr != nil {
					return nil, errors.New("failed to insert user")
				}
			}
			return nil, err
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

	// sendErr := utils.SendInvitationUrlEmail(data.Email, emailLink)
	// if sendErr != nil {
	// 	return c.Status(500).JSON(customerAuth.CustomerResponseDto{
	// 		Status:  false,
	// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
	// 	})
	// }

	_,sendErr := utils.SendEmail(data.Email, emailLink)
	if sendErr != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + sendErr.Error(),
		})
	}

	return c.Status(200).JSON(dealer.SendEmailDealerResDto{
		Status:  true,
		Message: "Successfully sent email.",
	})
}
