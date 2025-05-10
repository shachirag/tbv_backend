package storeHandlers

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// @Summary add store
// @Description add store
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
//
// @Param admin body store.AddStoreReqDto true "add store"
// @Produce json
// @Success 200 {object} store.AddStoreResDto
// @Router /admin/stores/add-store [post]
func AddStore(c *fiber.Ctx) error {
	var (
		storeColl = database.GetCollection("store")
		userColl  = database.GetCollection("user")
		data      store.AddStoreReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	existingFilter := bson.M{"tspId": data.TspId, "isDeleted": false}
	tspExists, err := storeColl.CountDocuments(ctx, existingFilter)
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}
	if tspExists > 0 {
		return c.Status(400).JSON(store.AddStoreResDto{
			Status:  false,
			Message: "Store with this tspId already exists.",
		})
	}

	storeEmailFilter := bson.M{"storeEmail": data.Email, "isDeleted": false}
	storeEmailExists, err := storeColl.CountDocuments(ctx, storeEmailFilter)
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}
	if storeEmailExists > 0 {
		return c.Status(400).JSON(store.AddStoreResDto{
			Status:  false,
			Message: "Store with this store email already exists.",
		})
	}

	if data.NewDealer != nil && data.NewMasterAgent != nil {
		if data.NewDealer.Email == data.NewMasterAgent.Email {
			return c.Status(400).JSON(store.AddStoreResDto{
				Status:  false,
				Message: "A dealer and a master agent cannot have the same email.",
			})
		}
	}

	storeId := primitive.NewObjectID()

	dealerFirstName := ""
	dealerLastName := ""
	dealerId := primitive.ObjectID{}
	if data.DealerId != nil {
		var dealerData entity.VeryUserEntity
		err = userColl.FindOne(ctx, bson.M{"_id": data.DealerId}).Decode(&dealerData)
		if err != nil {
			return c.Status(500).JSON(store.EditStoreResDto{
				Status:  false,
				Message: "Failed to get dealer data: " + err.Error(),
			})
		}

		update := bson.M{
			"$push": bson.M{
				"dealer.stores": storeId,
			},
		}

		_, err = userColl.UpdateOne(ctx, bson.M{"_id": data.DealerId}, update)
		if err != nil {
			return c.Status(500).JSON(store.EditStoreResDto{
				Status:  false,
				Message: "Failed to update dealer data: " + err.Error(),
			})
		}

		if dealerData.Dealer != nil {
			dealerFirstName = dealerData.Dealer.FirstName
			dealerLastName = dealerData.Dealer.LastName
		}
		dealerId = dealerData.Id
	} else if data.NewDealer != nil {
		emailFilter := bson.M{
			"dealer.contactEmails": primitive.Regex{Pattern: data.NewDealer.Email, Options: "i"},
			"status.isDeleted":     false,
			"status.isBlocked":     false,
			// "status.registration.registrationRequestStatus": "accepted",
		}

		emailCounts, err := userColl.CountDocuments(ctx, emailFilter)
		if err != nil {
			return c.Status(500).JSON(store.AddStoreResDto{
				Status:  false,
				Message: "Failed to count users: " + err.Error(),
			})
		}

		if emailCounts > 0 {
			return c.Status(500).JSON(store.AddStoreResDto{
				Status:  false,
				Message: fmt.Sprintf("this email %s is already exists", data.NewDealer.Email),
			})
		}

		numberFilter := bson.M{
			"dealer.contactNumbers": data.NewDealer.ContactNumber,
			"status.isDeleted":      false,
			"status.isBlocked":      false,
			// "status.registration.registrationRequestStatus": "accepted",
		}

		numberCounts, err := userColl.CountDocuments(ctx, numberFilter)
		if err != nil {
			return c.Status(500).JSON(store.AddStoreResDto{
				Status:  false,
				Message: "Failed to count users: " + err.Error(),
			})
		}

		number := ""
		if data.NewDealer != nil && data.NewDealer.ContactNumber != nil {
			number = *data.NewDealer.ContactNumber
		}

		if numberCounts > 0 {
			return c.Status(500).JSON(store.AddStoreResDto{
				Status:  false,
				Message: fmt.Sprintf("this number %s is already exists", number),
			})
		}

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
					{
						Title: "Export",
						Tag:   "export",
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

		dealerCounts, err := database.GetCollection("user").CountDocuments(ctx, bson.M{"role": "dealer"})
		if err != nil {
			return c.Status(500).JSON(store.AddStoreResDto{
				Status:  false,
				Message: "Failed to count users: " + err.Error(),
			})
		}

		din := fmt.Sprintf("%04d", dealerCounts+1)

		newDealer := entity.VeryUserEntity{
			Id:            primitive.NewObjectID(),
			Role:          "dealer",
			RoleShortName: "DLR",
			Din:           &din,
			Login: entity.Login{
				Email: data.NewDealer.Email,
			},
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			Dealer: &entity.DealerRoleEntity{
				FirstName: data.NewDealer.FirstName,
				LastName:  data.NewDealer.LastName,
				Email:     data.NewDealer.Email,
				MobileNumber: entity.MobileNumber{
					Number: number,
				},
				Stores:         []primitive.ObjectID{storeId},
				ContactNumbers: []string{number},
				ContactEmails:  []string{data.NewDealer.Email, data.Email},
			},
			Permissions: &defaultPermissions,
		}

		result, err := userColl.InsertOne(ctx, newDealer)
		if err != nil {
			return c.Status(500).JSON(store.AddStoreResDto{
				Status:  false,
				Message: "Failed to insert new dealer: " + err.Error(),
			})
		}
		dealerId = result.InsertedID.(primitive.ObjectID)
		dealerFirstName = data.NewDealer.FirstName
		dealerLastName = data.NewDealer.LastName
		if data.IssSendRegistrationLink != nil && *data.IssSendRegistrationLink {
			email := ""
			firstName := ""
			lastName := ""
			if data.NewDealer != nil {
				email = data.NewDealer.Email
				firstName = data.NewDealer.FirstName
				lastName = data.NewDealer.LastName
			}

			// tspIDBytes := []byte(strconv.FormatInt(data.TspId, 10))
			encodedEmail := base64.StdEncoding.EncodeToString([]byte(email))
			encodedRole := base64.StdEncoding.EncodeToString([]byte("dealer"))
			encodedMainStore := base64.StdEncoding.EncodeToString([]byte(data.TspId))
			tokenId := base64.StdEncoding.EncodeToString([]byte(primitive.NewObjectID().Hex()))
			expirationTimestamp := time.Now().UTC().Add(7 * 24 * time.Hour).Unix()
			encodedExpiration := base64.StdEncoding.EncodeToString([]byte(strconv.FormatInt(expirationTimestamp, 10)))
			emailLink := fmt.Sprintf("%s?email=%s&role=%s&mainTspId=%s&exp=%s&tokenId=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole, encodedMainStore, encodedExpiration, tokenId)
			fmt.Println(emailLink)
			sendErr := utils.SendInvitationUrlEmail(email, firstName+" "+lastName, emailLink)
			if sendErr != nil {
				return c.Status(500).JSON(store.AddStoreResDto{
					Status:  false,
					Message: "Internal server error, while sending email: " + sendErr.Error(),
				})
			}
			// _, sendErr := utils.SendEmail(email, emailLink)
			// if sendErr != nil {
			// 	return c.Status(500).JSON(store.AddStoreResDto{
			// 		Status:  false,
			// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
			// 	})
			// }
		}
	}

	masterAgentFirstName := ""
	masterAgentLastName := ""
	masterAgentId := primitive.ObjectID{}
	if data.MasterAgentId != nil {
		var masterAgentData entity.VeryUserEntity
		err = userColl.FindOne(ctx, bson.M{"_id": data.MasterAgentId}).Decode(&masterAgentData)
		if err != nil {
			return c.Status(500).JSON(store.EditStoreResDto{
				Status:  false,
				Message: "Failed to get masterAgent data: " + err.Error(),
			})
		}

		update := bson.M{
			"$push": bson.M{
				"masterAgent.stores": storeId,
			},
		}

		_, err = userColl.UpdateOne(ctx, bson.M{"_id": data.MasterAgentId}, update)
		if err != nil {
			return c.Status(500).JSON(store.EditStoreResDto{
				Status:  false,
				Message: "Failed to update masterAgent data: " + err.Error(),
			})
		}

		if masterAgentData.MasterAgent != nil {
			masterAgentFirstName = masterAgentData.MasterAgent.FirstName
			masterAgentLastName = masterAgentData.MasterAgent.LastName
		}
		masterAgentId = masterAgentData.Id
	} else if data.NewMasterAgent != nil {
		emailFilter := bson.M{
			"login.email":      primitive.Regex{Pattern: data.NewMasterAgent.Email, Options: "i"},
			"status.isDeleted": false,
			"status.isBlocked": false,
			// "status.registration.registrationRequestStatus": "accpeted",
		}

		emailCounts, err := userColl.CountDocuments(ctx, emailFilter)
		if err != nil {
			return c.Status(500).JSON(store.AddStoreResDto{
				Status:  false,
				Message: "Failed to count users: " + err.Error(),
			})
		}

		if emailCounts > 0 {
			return c.Status(500).JSON(store.AddStoreResDto{
				Status:  false,
				Message: fmt.Sprintf("this email %s is already exists", data.NewMasterAgent.Email),
			})
		}

		defaultPermissions := []entity.PermissionsData{
			{
				ToolName: "Incident Reports",
				Tool:     "incidentReports",
				Permissions: []entity.PermissionsEntityPart{{
					Title: "View",
					Tag:   "view",
				}},
			},
			{
				ToolName: "Sale Entry",
				Tool:     "salesEntry",
				Permissions: []entity.PermissionsEntityPart{{
					Title: "View",
					Tag:   "view",
				}},
			},
		}

		var encryptedPassword string
		var randomPassword string
		var hashedPassword []byte
		if data.IsSendLoginCreds != nil && *data.IsSendLoginCreds {
			randomPassword = utils.GenerateRandomPassword(12)
			hashedPassword, err = bcrypt.GenerateFromPassword([]byte(randomPassword), bcrypt.DefaultCost)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(store.AddStoreResDto{
					Status:  false,
					Message: "Failed to hash the password: " + err.Error(),
				})
			}
			encryptedPassword = string(hashedPassword)
		}

		// emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

		// if !emailRegex.MatchString(data.NewMasterAgent.Email) {
		// 	return c.Status(fiber.StatusBadRequest).JSON(store.AddStoreResDto{
		// 		Status:  false,
		// 		Message: "Invalid email format. Please enter a valid email address.",
		// 	})
		// }

		// emailParts := strings.Split(data.NewMasterAgent.Email, "@")
		// if len(emailParts) != 2 {
		// 	return c.Status(fiber.StatusBadRequest).JSON(store.AddStoreResDto{
		// 		Status:  false,
		// 		Message: "Invalid email structure.",
		// 	})
		// }
		// emailDomain := emailParts[1]

		// allowedTLDs := []string{".com", ".net", ".org", ".in", ".eu", ".co", ".io", ".uk", ".us", ".ca", ".de", ".au", ".gov", ".edu"}

		// isValidTLD := false
		// for _, tld := range allowedTLDs {
		// 	if strings.HasSuffix(emailDomain, tld) {
		// 		isValidTLD = true
		// 		break
		// 	}
		// }

		// if !isValidTLD {
		// 	return c.Status(fiber.StatusBadRequest).JSON(store.AddStoreResDto{
		// 		Status:  false,
		// 		Message: "Invalid domain. Supported TLDs are: .com, .net, .org, .in, .eu, .co, .io, .uk, .us, .ca, .de, .au, .gov, .edu.",
		// 	})
		// }

		registrationRequestStatus := "accepted"
		newMasterAgent := entity.VeryUserEntity{
			Id:            primitive.NewObjectID(),
			Role:          "masterAgent",
			RoleShortName: "MA",
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					IsRegistered:              true,
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			Login: entity.Login{
				Email: data.NewMasterAgent.Email,
			},
			MasterAgent: &entity.MasterAgentRoleEntity{
				FirstName: data.NewMasterAgent.FirstName,
				LastName:  data.NewMasterAgent.LastName,
				Address: entity.Address{
					Address: data.NewMasterAgent.Address,
				},
				IsApprovalReqIsMasterAgentAutoApprovaluest: false,
				Email: data.NewMasterAgent.Email,
				MobileNumber: entity.MobileNumber{
					DialCode: data.NewMasterAgent.Whatsapp.DialCode,
					Number:   data.NewMasterAgent.Whatsapp.Number,
				},
				Stores:   []primitive.ObjectID{storeId},
				Landline: data.NewMasterAgent.LandLine,
				Domain:   data.NewMasterAgent.Domain,
				// ContactNumbers: &numberData,
				// ContactEmails:  &emailData,
			},
			Permissions: &defaultPermissions,
		}

		if data.IsSendLoginCreds != nil && *data.IsSendLoginCreds {
			newMasterAgent.Login.Password = encryptedPassword
			email := ""
			firstName := ""
			lastName := ""
			if data.NewMasterAgent != nil {
				email = data.NewMasterAgent.Email
				firstName = data.NewMasterAgent.FirstName
				lastName = data.NewMasterAgent.LastName
			}

			fmt.Println(email)
			sendErr := utils.SendUserPasswordEmail(email, firstName+" "+lastName, randomPassword)
			if sendErr != nil {
				return c.Status(500).JSON(store.AddStoreResDto{
					Status:  false,
					Message: "Internal server error, while sending email: " + sendErr.Error(),
				})
			}

			// _, sendErr := utils.SendEmailLoginCreds(email, randomPassword)
			// if sendErr != nil {
			// 	return c.Status(500).JSON(store.AddStoreResDto{
			// 		Status:  false,
			// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
			// 	})
			// }
		}

		result, err := userColl.InsertOne(ctx, newMasterAgent)
		if err != nil {
			return c.Status(500).JSON(store.AddStoreResDto{
				Status:  false,
				Message: "Failed to insert new master agent: " + err.Error(),
			})
		}
		masterAgentId = result.InsertedID.(primitive.ObjectID)
		masterAgentFirstName = data.NewMasterAgent.FirstName
		masterAgentLastName = data.NewMasterAgent.LastName
	}
	fmt.Println("storeId", storeId)
	storeData := entity.VeryNewStoreEntity{
		Id:                  storeId,
		StoreWhatsAppNumber: data.WhatsApp,
		Dealer: entity.VeryDealerStoreEntity{
			Id:        dealerId,
			FirstName: dealerFirstName,
			LastName:  dealerLastName,
		},
		MasterAgent: entity.VeryMasterAgentStoreEntity{
			Id:        masterAgentId,
			FirstName: masterAgentFirstName,
			LastName:  masterAgentLastName,
		},
		IsDeleted:        false,
		DbaName:          data.DbaName,
		StorePhoneNumber: data.ContactNumber,
		StoreAddress: entity.Address{
			MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
			ZipCode:           data.BusinessAddress.ZipCode,
			State:             data.BusinessAddress.State,
			City:              data.BusinessAddress.City,
			Address:           data.BusinessAddress.Address,
		},
		BusinessName: data.BusinessName,
		StoreEmail:   strings.ToLower(data.Email),
		TspId:        data.TspId,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	_, err = storeColl.InsertOne(ctx, storeData)
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: "Failed to insert store data: " + err.Error(),
		})
	}

	return c.Status(200).JSON(store.AddStoreResDto{
		Status:  true,
		Message: "Store added successfully.",
	})
}
