package storeHandlers

import (
	"fmt"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// @Summary edit store
// @Description edit store
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
// @Param admin body store.EditStoreReqDto true "Update data of Incident"
// @Produce json
// @Success 200 {object} store.EditStoreResDto
// @Router /admin/stores/edit-store [put]
func EditStore(c *fiber.Ctx) error {
	var (
		storeColl = database.GetCollection("store")
		userColl  = database.GetCollection("user")
		data      store.EditStoreReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(store.EditStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{"_id": data.StoreId}

	var storeData entity.VeryNewStoreEntity
	err = storeColl.FindOne(ctx, filter).Decode(&storeData)
	if err != nil {
		return c.Status(500).JSON(store.EditStoreResDto{
			Status:  false,
			Message: "Failed to get store data: " + err.Error(),
		})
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
		if masterAgentData.MasterAgent != nil {
			masterAgentFirstName = masterAgentData.MasterAgent.FirstName
			masterAgentLastName = masterAgentData.MasterAgent.LastName
		}
		masterAgentId = masterAgentData.Id
	}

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
		if dealerData.Dealer != nil {
			dealerFirstName = dealerData.Dealer.FirstName
			dealerLastName = dealerData.Dealer.LastName
		}
		dealerId = dealerData.Id
	}

	if data.NewMasterAgent != nil {
		emailFilter := bson.M{
			"login.email":      primitive.Regex{Pattern: data.NewMasterAgent.Email, Options: "i"},
			"status.isDeleted": false,
			"status.isBlocked": false,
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
				Email: data.NewMasterAgent.Email,
				MobileNumber: entity.MobileNumber{
					DialCode: data.NewMasterAgent.Whatsapp.DialCode,
					Number:   data.NewMasterAgent.Whatsapp.Number,
				},
				Stores:   []primitive.ObjectID{data.StoreId},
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
			// sendErr := utils.SendInvitationUrlEmail(data.NewMasterAgent.Email, string(hashedPassword))
			// if sendErr != nil {
			// 	return c.Status(500).JSON(store.AddStoreResDto{
			// 		Status:  false,
			// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
			// 	})
			// }
			_, sendErr := utils.SendEmail(data.NewMasterAgent.Email, string(hashedPassword))
			if sendErr != nil {
				return c.Status(500).JSON(store.AddStoreResDto{
					Status:  false,
					Message: "Internal server error, while sending email: " + sendErr.Error(),
				})
			}
		}

		res, err := userColl.InsertOne(ctx, newMasterAgent)
		if err != nil {
			return c.Status(500).JSON(store.EditStoreResDto{
				Status:  false,
				Message: "Failed to insert new master agent: " + err.Error(),
			})
		}
		masterAgentId = res.InsertedID.(primitive.ObjectID)
		masterAgentFirstName = data.NewMasterAgent.FirstName
		masterAgentLastName = data.NewMasterAgent.LastName
	}

	if data.NewDealer != nil {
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
			"dealer.contactNumbers":                         data.NewDealer.ContactNumber,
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
			Login: entity.Login{
				Email: data.NewDealer.Email,
			},
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			Dealer: &entity.DealerRoleEntity{
				FirstName:      data.NewDealer.FirstName,
				LastName:       data.NewDealer.LastName,
				Stores:         []primitive.ObjectID{data.StoreId},
				Email:          data.NewDealer.Email,
				ContactNumbers: []string{number},
				ContactEmails:  []string{data.NewDealer.Email},
			},
			Permissions: &defaultPermissions,
		}
		res, err := userColl.InsertOne(ctx, newDealer)
		if err != nil {
			return c.Status(500).JSON(store.EditStoreResDto{
				Status:  false,
				Message: "Failed to insert new dealer: " + err.Error(),
			})
		}
		dealerId = res.InsertedID.(primitive.ObjectID)
		dealerFirstName = data.NewDealer.FirstName
		dealerLastName = data.NewDealer.LastName
	}

	storeUpdate := bson.M{
		"$set": bson.M{
			"twsNumber":             data.TwsNumber,
			"tspId":                 data.TspId,
			"storePhoneNumber":      data.StorePhoneNumber,
			"storeEmail":            data.StoreEmail,
			"businessName":          data.BusinessName,
			"dbaName":               data.DbaName,
			"storeWhatsAppNumber":   data.StoreWhatsAppNumber,
			"dealer.id":             dealerId,
			"dealer.firstName":      dealerFirstName,
			"dealer.lastName":       dealerLastName,
			"masterAgent.id":        masterAgentId,
			"masterAgent.firstName": masterAgentFirstName,
			"masterAgent.lastName":  masterAgentLastName,
			"businessAddress": bson.M{
				"mainOfficeAddress": data.StoreAddress.MainOfficeAddress,
				"zipCode":           data.StoreAddress.ZipCode,
				"state":             data.StoreAddress.State,
				"city":              data.StoreAddress.City,
				"address":           data.StoreAddress.Address,
			},
			"updatedAt": time.Now().UTC(),
		},
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.EditStoreResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (any, error) {
		_, err = storeColl.UpdateOne(sessCtx, filter, storeUpdate)
		if err != nil {
			return nil, err
		}
		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.EditStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(200).JSON(store.EditStoreResDto{
		Status:  true,
		Message: "Store updated successfully.",
	})
}
