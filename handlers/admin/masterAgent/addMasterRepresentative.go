package masterAgent

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/masterAgent"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// @Summary add master agent represenatative
// @Description add master agent represenatative
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
// @Param admin body masterAgent.AddMasterAgentRepReqDto true "Update data of Incident"
// @Produce json
// @Success 200 {object} masterAgent.AddMasterAgentRepResDto
// @Router /admin/masterAgents/add-masterAgent-representative [post]
func AddMasterAgentRepresentative(c *fiber.Ctx) error {
	var (
		data masterAgent.AddMasterAgentRepReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)

	filter := bson.M{"_id": middlewareData.Id}

	result := database.GetCollection("user").FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(masterAgent.AddMasterAgentRepResDto{
				Status:  false,
				Message: "user not found",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "Error finding user",
		})
	}

	var user entity.VeryUserEntity
	err = result.Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "Failed to decode user data: " + err.Error(),
		})
	}

	userFilter := bson.M{
		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
		"status.registration.registrationRequestStatus": "accepted",
	}

	exists, err := database.GetCollection("user").CountDocuments(ctx, userFilter)
	if err != nil {
		return c.Status(400).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "failed to count docs",
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "email is already in use",
		})
	}

	storeIds := []primitive.ObjectID{}
	masterAgentDomain := ""
	if user.MasterAgent != nil {
		masterAgentDomain = user.MasterAgent.Domain
		storeIds = user.MasterAgent.Stores
	}

	emailDomain, isValid := validateDomain(data.Email)
	if !isValid {
		return c.Status(fiber.StatusBadRequest).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "Invalid domain. Supported TLDs are: .com, .net, .org, .in, .eu, .co, .io, .uk, .us, .ca, .de, .au, .gov, .edu.",
		})
	}

	if emailDomain != masterAgentDomain {
		return c.Status(fiber.StatusBadRequest).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: fmt.Sprintf("The email domain '%s' of the MasterAgent Representative does not match your domain '%s'.", emailDomain, masterAgentDomain),
		})
	}

	if data.IsMasterAgentAutoApproval {
		var encryptedPassword string
		var randomPassword string
		var hashedPassword []byte
		randomPassword = utils.GenerateRandomPassword(12)
		hashedPassword, err = bcrypt.GenerateFromPassword([]byte(randomPassword), bcrypt.DefaultCost)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.AddMasterAgentRepResDto{
				Status:  false,
				Message: "Failed to hash the password: " + err.Error(),
			})
		}
		encryptedPassword = string(hashedPassword)

		requestStatus := "accepted"
		newEntity := entity.VeryUserEntity{
			Id:            primitive.NewObjectID(),
			Role:          "masterAgentRepresentative",
			RoleShortName: "MAR",
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					RegistrationRequestStatus: &requestStatus,
					IsRegistered:              true,
				},
			},
			Login: entity.Login{
				Email:    data.Email,
				Password: encryptedPassword,
			},
			MasterAgentRepresentative: &entity.MasterAgentRepresentativeRoleEntity{
				FirstName: data.RepName,
				Stores:    storeIds,
				Email:     data.Email,
				MobileNumber: entity.MobileNumber{
					Number: data.RepMobile,
				},
				Domain:        masterAgentDomain,
				Position:      data.RepPosition,
				MasterAgentId: (*primitive.ObjectID)(&middlewareData.Id),
			},
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Permissions: user.Permissions,
		}

		var existingUser any
		existingFilter := bson.M{
			"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
			"status.isDeleted": false,
			"status.isBlocked": false,
			"status.registration.registrationRequestStatus": "accepted",
		}
		err = database.GetCollection("user").FindOne(ctx, existingFilter).Decode(&existingUser)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				_, insertErr := database.GetCollection("user").InsertOne(ctx, newEntity)
				if insertErr != nil {
					return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
						Status:  false,
						Message: "failed to add user",
					})
				}
			} else {
				return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
					Status:  false,
					Message: "Internal server error" + err.Error(),
				})
			}
		}

		sendErr := utils.SendUserPasswordEmail(data.Email, data.RepName, randomPassword)
		if sendErr != nil {
			return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
				Status:  false,
				Message: "Internal server error, while sending email: " + sendErr.Error(),
			})
		}

		// _, sendErr := utils.SendEmailLoginCreds(data.Email, randomPassword)
		// if sendErr != nil {
		// 	return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
		// 		Status:  false,
		// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
		// 	})
		// }
	} else {
		var mainTspId string
		if user.MasterAgent != nil {
			if len(user.MasterAgent.Stores) > 0 {
				var storeData entity.VeryNewStoreEntity
				err := database.GetCollection("store").FindOne(ctx, bson.M{"_id": user.MasterAgent.Stores[0]}).Decode(&storeData)
				if err != nil {
					return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
						Status:  false,
						Message: "failed to get store",
					})
				}
				mainTspId = storeData.TspId
			}
		}
		// tspIDBytes := []byte(strconv.FormatInt(mainTspId, 10))
		encodedEmail := base64.StdEncoding.EncodeToString([]byte(data.Email))
		encodedRole := base64.StdEncoding.EncodeToString([]byte("masterAgentRepresentative"))
		encodedMainStore := base64.StdEncoding.EncodeToString([]byte(mainTspId))

		expirationTimestamp := time.Now().Add(7 * 24 * time.Hour).Unix()
		tokenId := base64.StdEncoding.EncodeToString([]byte(primitive.NewObjectID().Hex()))
		encodedExpiration := base64.StdEncoding.EncodeToString([]byte(strconv.FormatInt(expirationTimestamp, 10)))
		emailLink := fmt.Sprintf("%s?email=%s&role=%s&mainTspId=%s&exp=%s&tokenId=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole, encodedMainStore, encodedExpiration, tokenId)
		fmt.Println(emailLink)
		sendErr := utils.SendInvitationUrlEmail(data.Email, data.RepName, emailLink)
		if sendErr != nil {
			return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
				Status:  false,
				Message: "Internal server error, while sending email: " + sendErr.Error(),
			})
		}
		// _, sendErr := utils.SendEmail(data.Email, emailLink)
		// if sendErr != nil {
		// 	return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
		// 		Status:  false,
		// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
		// 	})
		// }
		// registrationRequestStatus := "pending"
		newEntity := entity.VeryUserEntity{
			Id:            primitive.NewObjectID(),
			Role:          "masterAgentRepresentative",
			RoleShortName: "MAR",
			Login: entity.Login{
				Email: data.Email,
			},
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
			},
			MasterAgentRepresentative: &entity.MasterAgentRepresentativeRoleEntity{
				FirstName: data.RepName,
				Stores:    storeIds,
				Email:     data.Email,
				MobileNumber: entity.MobileNumber{
					Number: data.RepMobile,
				},
				Domain:        masterAgentDomain,
				Position:      data.RepPosition,
				MasterAgentId: (*primitive.ObjectID)(&middlewareData.Id),
			},
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Permissions: user.Permissions,
		}
		_, insertErr := database.GetCollection("user").InsertOne(ctx, newEntity)
		if insertErr != nil {
			return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
				Status:  false,
				Message: "failed to add user",
			})
		}
	}

	return c.Status(200).JSON(masterAgent.AddMasterAgentRepResDto{
		Status:  true,
		Message: "Master Agent representative added successfully.",
	})

}

var allowedTLDs = map[string]bool{
	".com": true, ".net": true, ".org": true, ".in": true, ".eu": true,
	".co": true, ".io": true, ".uk": true, ".us": true, ".ca": true,
	".de": true, ".au": true, ".gov": true, ".edu": true,
}

func validateDomain(email string) (string, bool) {
	emailParts := strings.Split(email, "@")
	if len(emailParts) != 2 {
		return "", false
	}

	emailDomain := emailParts[1]
	domainParts := strings.Split(emailDomain, ".")
	if len(domainParts) < 2 {
		return "", false
	}

	tld := "." + domainParts[len(domainParts)-1]

	if _, exists := allowedTLDs[tld]; !exists {
		return "", false
	}

	return emailDomain, true
}
