package dealer

import (
	"encoding/base64"
	"fmt"
	"os"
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
// @Tags admin
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body dealer.SendEmailDealerReqDto true "dealer"
// @Produce json
// @Success 200 {object} dealer.SendEmailDealerResDto
// @Router /customerAdmin/common/send-email-link-md [post]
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
			Message: fmt.Sprintf("this %s is already added", data.Email),
		})
	}

	encodedEmail := base64.StdEncoding.EncodeToString([]byte(data.Email))
	encodedRole := base64.StdEncoding.EncodeToString([]byte("dealer"))
	emailLink := fmt.Sprintf("%s?email=%s&role=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole)

	var newEntity entity.VeryUserEntity
	userId := primitive.NewObjectID()
	defaultPermissions := []entity.PermissionsData{
		{
			ToolName: "Incident Reports",
			Tool:     "incidentReports",
			Permissions: []entity.PermissionsEntityPart{
				{
					Title: "Create",
					Tag:   "create",
				},
				{
					Title: "Update",
					Tag:   "update",
					SubPermissions: &[]entity.SubPermissions{
						{
							Title: "update own tsp",
							Tag:   "updateOwnTsp",
						},
					},
				},
				{
					Title: "View",
					Tag:   "view",
				},
				{
					Title: "Delete",
					Tag:   "delete",
					SubPermissions: &[]entity.SubPermissions{
						{
							Title: "delete own tsp",
							Tag:   "deleteOwnTsp",
						},
					},
				},
			},
		},
		{
			ToolName: "Sale Entry",
			Tool:     "salesEntry",
			Permissions: []entity.PermissionsEntityPart{
				{
					Title: "Create",
					Tag:   "create",
				},
				{
					Title: "Update",
					Tag:   "update",
					SubPermissions: &[]entity.SubPermissions{
						{
							Title: "update own tsp",
							Tag:   "updateOwnTsp",
						},
					},
				},
				{
					Title: "View",
					Tag:   "view",
				},
				{
					Title: "Delete",
					Tag:   "delete",
					SubPermissions: &[]entity.SubPermissions{
						{
							Title: "delete own tsp",
							Tag:   "deleteOwnTsp",
						},
					},
				},
				{
					Title: "Export",
					Tag:   "export",
				},
			},
		},
	}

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
		RoleShortName: "DLA",
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
		Permissions:   &defaultPermissions,
	}

	filter := bson.M{
		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
	}

	// abc, _ := json.Marshal(filter)
	// fmt.Println(string(abc))

	var existingUser interface{}
	err = database.GetCollection("user").FindOne(ctx, filter).Decode(&existingUser)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			_, insertErr := database.GetCollection("user").InsertOne(ctx, newEntity)
			if insertErr != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
					Status:  false,
					Message: "failed to insert error" + err.Error(),
				})
			}
		} else {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
				Status:  false,
				Message: "internal server error" + err.Error(),
			})
		}
	}

	// sendErr := utils.SendInvitationUrlEmail(data.Email, emailLink)
	// if sendErr != nil {
	// 	return c.Status(500).JSON(customerAuth.CustomerResponseDto{
	// 		Status:  false,
	// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
	// 	})
	// }

	_, sendErr := utils.SendEmail(data.Email, emailLink)
	if sendErr != nil {
		return c.Status(500).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + sendErr.Error(),
		})
	}

	return c.Status(200).JSON(dealer.SendEmailDealerResDto{
		Status:  true,
		Message: "Successfully sent email.",
		Url:     emailLink,
	})
}
