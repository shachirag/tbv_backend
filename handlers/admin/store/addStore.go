package storeHandlers

import (
	"encoding/base64"
	"fmt"
	"os"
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

	filter := bson.M{"tspId": data.TspId}
	exists, err := storeColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}
	if exists > 0 {
		return c.Status(400).JSON(store.AddStoreResDto{
			Status:  false,
			Message: "Store with this tspId already exists.",
		})
	}

	var dealerId, masterAgentId primitive.ObjectID
	var dealerFirstName, dealerLastName, masterAgentFirstName, masterAgentLastName string
	storeId := primitive.NewObjectID()

	if data.DealerId != nil {
		dealerId = *data.DealerId
	} else if data.NewDealer != nil {
		emailFilter := bson.M{
			"dealer.contactEmails":                          primitive.Regex{Pattern: data.NewDealer.Email, Options: "i"},
			"status.isDeleted":                              false,
			"status.isBlocked":                              false,
			"status.registration.registrationRequestStatus": "accepted",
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
			"masterAgent.contactNumbers":                    data.NewDealer.ContactNumber,
			"status.isDeleted":                              false,
			"status.isBlocked":                              false,
			"status.registration.registrationRequestStatus": "accepted",
		}

		numberCounts, err := userColl.CountDocuments(ctx, numberFilter)
		if err != nil {
			return c.Status(500).JSON(store.AddStoreResDto{
				Status:  false,
				Message: "Failed to count users: " + err.Error(),
			})
		}

		number := ""
		if data.NewDealer.ContactNumber != nil {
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

		newDealer := entity.VeryUserEntity{
			Id:            primitive.NewObjectID(),
			Role:          "dealer",
			RoleShortName: "DLR",
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
			Dealer: &entity.DealerRoleEntity{
				FirstName:      data.NewDealer.FirstName,
				LastName:       data.NewDealer.LastName,
				Stores:         []primitive.ObjectID{storeId},
				ContactNumbers: []string{number},
				ContactEmails:  []string{data.NewDealer.Email},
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
			encodedEmail := base64.StdEncoding.EncodeToString([]byte(data.Email))
			encodedRole := base64.StdEncoding.EncodeToString([]byte("dealer"))
			emailLink := fmt.Sprintf("%s?email=%s&role=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole)
			fmt.Println(emailLink)
			// _, sendErr := utils.SendEmail(data.Email, emailLink)
			// if sendErr != nil {
			// 	return c.Status(500).JSON(store.AddStoreResDto{
			// 		Status:  false,
			// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
			// 	})
			// }
		}
	}

	if data.MasterAgentId != nil {
		masterAgentId = *data.MasterAgentId
	} else if data.NewMasterAgent != nil {
		emailFilter := bson.M{
			"masterAgent.contactEmails":                     primitive.Regex{Pattern: data.NewMasterAgent.Email, Options: "i"},
			"status.isDeleted":                              false,
			"status.isBlocked":                              false,
			"status.registration.registrationRequestStatus": "accpeted",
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
		var hashedPassword []byte
		if data.IsSendLoginCreds != nil && *data.IsSendLoginCreds {
			randomPassword := utils.GenerateRandomPassword(12)
			hashedPassword, err = bcrypt.GenerateFromPassword([]byte(randomPassword), bcrypt.DefaultCost)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(store.AddStoreResDto{
					Status:  false,
					Message: "Failed to hash the password: " + err.Error(),
				})
			}
			encryptedPassword = string(hashedPassword)
		}

		registrationRequestStatus := "accepted"
		newMasterAgent := entity.VeryUserEntity{
			Id:            storeId,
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
			newMasterAgent.Login = entity.Login{
				Password: encryptedPassword,
			}
			sendErr := utils.SendInvitationUrlEmail(data.Email, string(hashedPassword))
			if sendErr != nil {
				return c.Status(500).JSON(store.AddStoreResDto{
					Status:  false,
					Message: "Internal server error, while sending email: " + sendErr.Error(),
				})
			}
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

	storeData := entity.VeryNewStoreEntity{
		Id:                  primitive.NewObjectID(),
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

// package storeHandlers

// import (
// 	"encoding/base64"
// 	"fmt"
// 	"os"
// 	"strings"
// 	"tbvAssistant/database"
// 	"tbvAssistant/dto/admin/store"
// 	"tbvAssistant/entity"
// 	"tbvAssistant/utils"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"golang.org/x/crypto/bcrypt"
// )

// // @Summary add store
// // @Description add store
// // @Tags admin
// // @Accept json
// //
// // @Param Authorization header	string true	"Authentication header"
// //
// // @Param admin body store.AddStoreReqDto true "add store"
// // @Produce json
// // @Success 200 {object} store.AddStoreResDto
// // @Router /admin/stores/add-store [post]
// func AddStore(c *fiber.Ctx) error {
// 	var (
// 		storeColl = database.GetCollection("store")
// 		userColl  = database.GetCollection("user")
// 		data      store.AddStoreReqDto
// 	)

// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(store.AddStoreResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	filter := bson.M{"tspId": data.TspId}
// 	exists, err := storeColl.CountDocuments(ctx, filter)
// 	if err != nil {
// 		return c.Status(500).JSON(store.AddStoreResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}
// 	if exists > 0 {
// 		return c.Status(400).JSON(store.AddStoreResDto{
// 			Status:  false,
// 			Message: "Store with this tspId already exists.",
// 		})
// 	}

// 	// if data.DealerId == nil && data.MasterAgentId == nil {
// 	var newDealerId, newMasterAgentId primitive.ObjectID
// 	if data.NewDealer != nil {
// 		emailFilter := bson.M{
// 			"dealer.contactEmails":                          primitive.Regex{Pattern: data.NewDealer.Email, Options: "i"},
// 			"status.isDeleted":                              false,
// 			"status.isBlocked":                              false,
// 			"status.registration.registrationRequestStatus": "accepted",
// 		}

// 		emailCounts, err := userColl.CountDocuments(ctx, emailFilter)
// 		if err != nil {
// 			return c.Status(500).JSON(store.AddStoreResDto{
// 				Status:  false,
// 				Message: "Failed to count users: " + err.Error(),
// 			})
// 		}

// 		if emailCounts > 0 {
// 			return c.Status(500).JSON(store.AddStoreResDto{
// 				Status:  false,
// 				Message: fmt.Sprintf("this email %s is already exists", data.NewDealer.Email),
// 			})
// 		}

// 		numberFilter := bson.M{
// 			"dealer.contactNumbers":                         data.NewDealer.ContactNumber,
// 			"status.isDeleted":                              false,
// 			"status.isBlocked":                              false,
// 			"status.registration.registrationRequestStatus": "accepted",
// 		}

// 		numberCounts, err := userColl.CountDocuments(ctx, numberFilter)
// 		if err != nil {
// 			return c.Status(500).JSON(store.AddStoreResDto{
// 				Status:  false,
// 				Message: "Failed to count users: " + err.Error(),
// 			})
// 		}

// 		number := ""
// 		if data.NewDealer.ContactNumber != nil {
// 			number = *data.NewDealer.ContactNumber
// 		}

// 		if numberCounts > 0 {
// 			return c.Status(500).JSON(store.AddStoreResDto{
// 				Status:  false,
// 				Message: fmt.Sprintf("this number %s is already exists", number),
// 			})
// 		}

// 		newDealer := entity.VeryUserEntity{
// 			Id:            primitive.NewObjectID(),
// 			Role:          "dealer",
// 			RoleShortName: "DLR",
// 			CreatedAt:     time.Now().UTC(),
// 			UpdatedAt:     time.Now().UTC(),
// 			Dealer: &entity.DealerRoleEntity{
// 				FirstName:      data.NewDealer.FirstName,
// 				LastName:       data.NewDealer.LastName,
// 				ContactNumbers: []string{number},
// 				ContactEmails:  []string{data.NewDealer.Email},
// 			},
// 		}
// 		_, err = userColl.InsertOne(ctx, newDealer)
// 		if err != nil {
// 			return c.Status(500).JSON(store.AddStoreResDto{
// 				Status:  false,
// 				Message: "Failed to insert new dealer: " + err.Error(),
// 			})
// 		}
// 		newDealerId = newDealer.Id
// 		if data.IssSendRegistrationLink != nil && *data.IssSendRegistrationLink {
// 			encodedEmail := base64.StdEncoding.EncodeToString([]byte(data.Email))
// 			encodedRole := base64.StdEncoding.EncodeToString([]byte("dealer"))
// 			emailLink := fmt.Sprintf("%s?email=%s&role=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole)
// 			fmt.Println(emailLink)
// 			// _, sendErr := utils.SendEmail(data.Email, emailLink)
// 			// if sendErr != nil {
// 			// 	return c.Status(500).JSON(store.AddStoreResDto{
// 			// 		Status:  false,
// 			// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
// 			// 	})
// 			// }
// 		}
// 	}

// 	if data.NewMasterAgent != nil {
// 		emailFilter := bson.M{
// 			"masterAgent.contactEmails":                     primitive.Regex{Pattern: data.NewMasterAgent.Email, Options: "i"},
// 			"status.isDeleted":                              false,
// 			"status.isBlocked":                              false,
// 			"status.registration.registrationRequestStatus": "accpeted",
// 		}

// 		emailCounts, err := userColl.CountDocuments(ctx, emailFilter)
// 		if err != nil {
// 			return c.Status(500).JSON(store.AddStoreResDto{
// 				Status:  false,
// 				Message: "Failed to count users: " + err.Error(),
// 			})
// 		}

// 		if emailCounts > 0 {
// 			return c.Status(500).JSON(store.AddStoreResDto{
// 				Status:  false,
// 				Message: fmt.Sprintf("this email %s is already exists", data.NewMasterAgent.Email),
// 			})
// 		}

// 		numberFilter := bson.M{
// 			"masterAgent.contactNumbers":                    data.NewDealer.ContactNumber,
// 			"status.isDeleted":                              false,
// 			"status.isBlocked":                              false,
// 			"status.registration.registrationRequestStatus": "accepted",
// 		}

// 		numberCounts, err := userColl.CountDocuments(ctx, numberFilter)
// 		if err != nil {
// 			return c.Status(500).JSON(store.AddStoreResDto{
// 				Status:  false,
// 				Message: "Failed to count users: " + err.Error(),
// 			})
// 		}

// 		number := ""
// 		if data.NewDealer.ContactNumber != nil {
// 			number = *data.NewDealer.ContactNumber
// 		}

// 		if numberCounts > 0 {
// 			return c.Status(500).JSON(store.AddStoreResDto{
// 				Status:  false,
// 				Message: fmt.Sprintf("this number %s is already exists", number),
// 			})
// 		}

// 		var encryptedPassword string
// 		var hashedPassword []byte
// 		if data.IsSendLoginCreds != nil && *data.IsSendLoginCreds {
// 			randomPassword := utils.GenerateRandomPassword(12)
// 			hashedPassword, err = bcrypt.GenerateFromPassword([]byte(randomPassword), bcrypt.DefaultCost)
// 			if err != nil {
// 				return c.Status(fiber.StatusInternalServerError).JSON(store.AddStoreResDto{
// 					Status:  false,
// 					Message: "Failed to hash the password: " + err.Error(),
// 				})
// 			}
// 			encryptedPassword = string(hashedPassword)
// 		}

// 		// numberData := []string{number}
// 		// emailData := []string{data.NewDealer.Email}
// 		newMasterAgent := entity.VeryUserEntity{
// 			Id:            primitive.NewObjectID(),
// 			Role:          "masterAgent",
// 			RoleShortName: "MA",
// 			CreatedAt:     time.Now().UTC(),
// 			UpdatedAt:     time.Now().UTC(),
// 			Login: entity.Login{
// 				Email: data.NewMasterAgent.Email,
// 			},
// 			MasterAgent: &entity.MasterAgentRoleEntity{
// 				FirstName: data.NewMasterAgent.FirstName,
// 				LastName:  data.NewMasterAgent.LastName,
// 				Address: entity.Address{
// 					Address: data.NewMasterAgent.Address,
// 				},
// 				MobileNumber: entity.MobileNumber{
// 					DialCode: data.NewMasterAgent.Whatsapp.DialCode,
// 					Number:   data.NewMasterAgent.Whatsapp.Number,
// 				},
// 				Landline: data.NewMasterAgent.LandLine,
// 				Domain:   data.NewMasterAgent.Domain,
// 				// ContactNumbers: &numberData,
// 				// ContactEmails:  &emailData,
// 			},
// 		}
// 		if data.IsSendLoginCreds != nil && *data.IsSendLoginCreds {
// 			newMasterAgent.Login = entity.Login{
// 				Password: encryptedPassword,
// 			}
// 			sendErr := utils.SendInvitationUrlEmail(data.Email, string(hashedPassword))
// 			if sendErr != nil {
// 				return c.Status(500).JSON(store.AddStoreResDto{
// 					Status:  false,
// 					Message: "Internal server error, while sending email: " + sendErr.Error(),
// 				})
// 			}
// 		}
// 		_, err = userColl.InsertOne(ctx, newMasterAgent)
// 		if err != nil {
// 			return c.Status(500).JSON(store.AddStoreResDto{
// 				Status:  false,
// 				Message: "Failed to insert new master agent: " + err.Error(),
// 			})
// 		}
// 		encodedEmail := base64.StdEncoding.EncodeToString([]byte(data.Email))
// 		encodedRole := base64.StdEncoding.EncodeToString([]byte("masterAgent"))
// 		emailLink := fmt.Sprintf("%s?email=%s&role=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole)
// 		// _, sendErr := utils.SendEmail(data.Email, emailLink)
// 		// if sendErr != nil {
// 		// 	return c.Status(500).JSON(store.AddStoreResDto{
// 		// 		Status:  false,
// 		// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
// 		// 	})
// 		// }
// 		fmt.Println(emailLink)
// 		newMasterAgentId = newMasterAgent.Id
// 	}

// 	data.DealerId = &newDealerId
// 	data.MasterAgentId = &newMasterAgentId
// 	// }

// 	var users []entity.VeryUserEntity
// 	cursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": []primitive.ObjectID{*data.DealerId, *data.MasterAgentId}}})
// 	if err != nil {
// 		return c.Status(500).JSON(store.AddStoreResDto{
// 			Status:  false,
// 			Message: "Failed to fetch user data: " + err.Error(),
// 		})
// 	}
// 	if err = cursor.All(ctx, &users); err != nil {
// 		return c.Status(500).JSON(store.AddStoreResDto{
// 			Status:  false,
// 			Message: "Failed to decode user data: " + err.Error(),
// 		})
// 	}

// 	var dealerData, masterAgentData entity.VeryUserEntity
// 	for _, user := range users {
// 		if user.Id == *data.DealerId {
// 			dealerData = user
// 		} else if user.Id == *data.MasterAgentId {
// 			masterAgentData = user
// 		}
// 	}

// 	if dealerData.Id.IsZero() {
// 		return c.Status(fiber.StatusNotFound).JSON(store.StoreDetailResDto{
// 			Status:  false,
// 			Message: "Dealer not found",
// 		})
// 	}
// 	if masterAgentData.Id.IsZero() {
// 		return c.Status(fiber.StatusNotFound).JSON(store.StoreDetailResDto{
// 			Status:  false,
// 			Message: "MasterAgent not found",
// 		})
// 	}

// 	dealerFirstName, dealerLastName := dealerData.Dealer.FirstName, dealerData.Dealer.LastName
// 	masterAgentFirstName, masterAgentLastName := masterAgentData.MasterAgent.FirstName, masterAgentData.MasterAgent.LastName

// 	storeData := entity.VeryNewStoreEntity{
// 		Id:                  primitive.NewObjectID(),
// 		StoreWhatsAppNumber: data.WhatsApp,
// 		Dealer: entity.VeryDealerStoreEntity{
// 			Id:        *data.DealerId,
// 			FirstName: dealerFirstName,
// 			LastName:  dealerLastName,
// 		},
// 		MasterAgent: entity.VeryMasterAgentStoreEntity{
// 			Id:        *data.MasterAgentId,
// 			FirstName: masterAgentFirstName,
// 			LastName:  masterAgentLastName,
// 		},
// 		IsDeleted:        false,
// 		DbaName:          data.DbaName,
// 		StorePhoneNumber: data.ContactNumber,
// 		StoreAddress: entity.Address{
// 			MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
// 			ZipCode:           data.BusinessAddress.ZipCode,
// 			State:             data.BusinessAddress.State,
// 			City:              data.BusinessAddress.City,
// 			Address:           data.BusinessAddress.Address,
// 		},
// 		BusinessName: data.BusinessName,
// 		StoreEmail:   strings.ToLower(data.Email),
// 		TspId:        data.TspId,
// 		CreatedAt:    time.Now().UTC(),
// 		UpdatedAt:    time.Now().UTC(),
// 	}

// 	_, err = storeColl.InsertOne(ctx, storeData)
// 	if err != nil {
// 		return c.Status(500).JSON(store.AddStoreResDto{
// 			Status:  false,
// 			Message: "Failed to insert store data: " + err.Error(),
// 		})
// 	}

// 	return c.Status(200).JSON(store.AddStoreResDto{
// 		Status:  true,
// 		Message: "Store added successfully.",
// 	})
// }
