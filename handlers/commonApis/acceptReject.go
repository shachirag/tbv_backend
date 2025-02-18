package commonApis

// import (
// 	"context"
// 	"errors"
// 	"os"
// 	"tbvAssistant/database"
// 	dealer "tbvAssistant/dto/admin/dealer"
// 	"tbvAssistant/dto/middleware"
// 	"tbvAssistant/entity"
// 	"tbvAssistant/utils"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// )

// // @Summary accept or reject request
// // @Description accept or reject request
// // @Tags commonApis
// // @Accept json
// //
// // @Param Authorization header	string true	"Authentication header"
// //
// // @Param admin body dealer.AcceptRejectInvitationReqDto true "Update data of Incident"
// // @Produce json
// // @Success 200 {object} dealer.AcceptRejectInvitationResDto
// // @Router /customerAdmin/common/acceptOrRejectRequest [post]
// func AcceptOrRejectRequest(c *fiber.Ctx) error {
// 	var (
// 		data dealer.AcceptRejectInvitationReqDto
// 	)

// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(dealer.AcceptRejectInvitationResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	middlewareData := middleware.GetMiddlewareData(c)

// 	var inboxData entity.InboxEntity

// 	inboxColl := database.GetCollection("inbox")

// 	err = inboxColl.FindOne(ctx, bson.M{"_id": data.RequestId}).Decode(&inboxData)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusNotFound).JSON(dealer.AcceptRejectInvitationResDto{
// 				Status:  false,
// 				Message: "inbox not found",
// 			})
// 		}
// 		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
// 			Status:  false,
// 			Message: "Failed to fetch inbox from MongoDB: " + err.Error(),
// 		})
// 	}

// 	var userEntity entity.VeryUserEntity
// 	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": inboxData.UserId}).Decode(&userEntity)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
// 				Status:  false,
// 				Message: "User not found",
// 			})
// 		}
// 		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
// 			Status:  false,
// 			Message: "Internal Server Error",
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

// 		storeIds := []primitive.ObjectID{}
// 		var updateErr error
// 		switch data.Role {
// 		case "dealer":
// 			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
// 		case "masterAgent":
// 			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
// 		case "districtManager":
// 			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
// 			simpleStoreIds := []primitive.ObjectID{}
// 			if userEntity.Stores != nil {
// 				simpleStoreIds = append(simpleStoreIds, *userEntity.Stores...)
// 			}
// 			districtStoreIds := []primitive.ObjectID{}
// 			districtIds := []primitive.ObjectID{}
// 			if userEntity.DistrictStores != nil {
// 				for _, districtStore := range *userEntity.DistrictStores {
// 					districtStoreIds = append(districtStoreIds, districtStore.StoreIds...)
// 					districtIds = append(districtIds, districtStore.Id)
// 				}
// 			}
// 			storeIds = append(simpleStoreIds, districtStoreIds...)

// 			if userEntity.DistrictStores != nil {
// 				districtFilter := bson.M{
// 					"_id": bson.M{
// 						"$in": districtIds,
// 					},
// 				}

// 				districtUpdate := bson.M{
// 					"$push": bson.M{
// 						"districtManagers": inboxData.UserId,
// 					},
// 				}

// 				_, err = database.GetCollection("district").UpdateMany(sessCtx, districtFilter, districtUpdate)
// 				if err != nil {
// 					return nil, errors.New("failed to update district")
// 				}

// 				storeFilter := bson.M{
// 					"_id": bson.M{
// 						"$in": districtStoreIds,
// 					},
// 				}

// 				var stores []entity.VeryNewStoreEntity
// 				cursor, err := database.GetCollection("store").Find(sessCtx, storeFilter)
// 				if err != nil {
// 					return nil, errors.New("failed to fetch stores")
// 				}
// 				defer cursor.Close(sessCtx)

// 				if err = cursor.All(sessCtx, &stores); err != nil {
// 					return nil, errors.New("failed to decode stores")
// 				}

// 				storeDistrictMap := make(map[primitive.ObjectID]primitive.ObjectID)
// 				for _, districtStore := range *userEntity.DistrictStores {
// 					for _, storeId := range districtStore.StoreIds {
// 						storeDistrictMap[storeId] = districtStore.Id
// 					}
// 				}

// 				var bulkOperations []mongo.WriteModel
// 				for _, store := range stores {
// 					if districtID, exists := storeDistrictMap[store.Id]; exists {
// 						update := mongo.NewUpdateOneModel().
// 							SetFilter(bson.M{"_id": store.Id}).
// 							SetUpdate(bson.M{"$set": bson.M{"districtId": districtID}})

// 						bulkOperations = append(bulkOperations, update)
// 					}
// 				}

// 				if len(bulkOperations) > 0 {
// 					_, err = database.GetCollection("store").BulkWrite(sessCtx, bulkOperations)
// 					if err != nil {
// 						return nil, errors.New("failed to update stores with district IDs")
// 					}
// 				}
// 			}

// 		case "storeManager":
// 			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
// 			if userEntity.Stores != nil {
// 				storeIds = append(storeIds, *userEntity.Stores...)
// 			}
// 		case "storeAssistantManager":
// 			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
// 			if userEntity.Stores != nil {
// 				storeIds = append(storeIds, *userEntity.Stores...)
// 			}
// 		case "storeAssociate":
// 			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
// 			if userEntity.Stores != nil {
// 				storeIds = append(storeIds, *userEntity.Stores...)
// 			}
// 		case "operation":
// 			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
// 			if userEntity.Stores != nil {
// 				storeIds = append(storeIds, *userEntity.Stores...)
// 			}
// 		default:
// 			return nil, errors.New("invalid role")
// 		}
// 		if updateErr != nil {
// 			return nil, updateErr
// 		}

// 		inboxFilter := bson.M{
// 			"_id": data.RequestId,
// 		}

// 		inboxUpdate := bson.M{
// 			"$set": bson.M{
// 				"status": data.Status,
// 			},
// 		}

// 		_, err := database.GetCollection("inbox").UpdateOne(sessCtx, inboxFilter, inboxUpdate)
// 		if err != nil {
// 			return nil, errors.New("failed to update inbox" + err.Error())
// 		}

// 		if len(storeIds) > 0 {
// 			if data.Status == "accepted" {
// 				storeFilter := bson.M{
// 					"_id": bson.M{
// 						"$in": storeIds,
// 					},
// 				}

// 				storeUpdate := bson.M{}

// 				if data.Role == "districtManager" {
// 					storeUpdate = bson.M{
// 						"$push": bson.M{
// 							"districtManagers": inboxData.UserId,
// 						},
// 					}
// 				} else if data.Role == "storeManager" {
// 					storeUpdate = bson.M{
// 						"$push": bson.M{
// 							"storeManagers": inboxData.UserId,
// 						},
// 					}
// 				} else if data.Role == "storeAssistantManager" {
// 					storeUpdate = bson.M{
// 						"$push": bson.M{
// 							"storeAssociateManagers": inboxData.UserId,
// 						},
// 					}
// 				} else if data.Role == "storeAssociate" {
// 					storeUpdate = bson.M{
// 						"$push": bson.M{
// 							"storeAssociates": inboxData.UserId,
// 						},
// 					}
// 				} else if data.Role == "operation" {
// 					storeUpdate = bson.M{
// 						"$push": bson.M{
// 							"operations": inboxData.UserId,
// 						},
// 					}
// 				}

// 				_, err = database.GetCollection("store").UpdateMany(sessCtx, storeFilter, storeUpdate)
// 				if err != nil {
// 					return nil, errors.New("failed to update store" + err.Error())
// 				}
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

// 	if data.Status == "accepted" {
// 		// err = utils.SendInvitationUrlEmail(userEntity.Login.Email, os.Getenv("WEBSITE_URL"))
// 		// if err != nil {
// 		// 	return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
// 		// 		Status:  false,
// 		// 		Message: "Invitation accepted, but failed to send email: " + err.Error(),
// 		// 	})
// 		// }

// 		_, sendErr := utils.SendEmail(userEntity.Login.Email,  os.Getenv("WEBSITE_URL"))
// 		if sendErr != nil {
// 			return c.Status(500).JSON(dealer.AcceptRejectInvitationResDto{
// 				Status:  false,
// 				Message: "Internal server error, while sending email: " + sendErr.Error(),
// 			})
// 		}
// 	}

// 	message := ""
// 	if data.Status == "accepted" {
// 		message = "invitation accepted"
// 	} else {
// 		message = "invitation rejected"
// 	}

// 	return c.Status(fiber.StatusOK).JSON(dealer.AcceptRejectInvitationResDto{
// 		Status:  true,
// 		Message: message,
// 	})
// }

// func updateUserData(ctx context.Context, id primitive.ObjectID, role string, status string, middlewareData middleware.MiddlwareDto) error {
// 	filter := bson.M{"_id": id}

// 	update := bson.M{}
// 	unsetFields := bson.M{}
// 	if status == "accepted" {
// 		if role == "districtManager" {
// 			unsetFields["stores"] = ""
// 			unsetFields["districtStores"] = ""
// 		} else {
// 			unsetFields["stores"] = ""
// 		}
// 		update = bson.M{
// 			"$set": bson.M{
// 				"status.registration.isRegistered":                true,
// 				"status.registration.registrationRequestStatus":   status,
// 				"status.registration.registrationAcceptedBy.id":   middlewareData.Id,
// 				"status.registration.registrationAcceptedBy.role": middlewareData.Role,
// 			},
// 		}
// 		if len(unsetFields) > 0 {
// 			update["$unset"] = unsetFields
// 		}
// 	} else if status == "rejected" {
// 		if role == "districtManager" {
// 			unsetFields["stores"] = ""
// 			unsetFields["districtStores"] = ""
// 		} else {
// 			unsetFields["stores"] = ""
// 		}

// 		update = bson.M{
// 			"$set": bson.M{
// 				"status.registration.registrationRequestStatus": status,
// 			},
// 		}
// 		if len(unsetFields) > 0 {
// 			update["$unset"] = unsetFields
// 		}
// 	} else {
// 		return errors.New("invalid status")
// 	}

// 	_, err := database.GetCollection("user").UpdateOne(ctx, filter, update)
// 	if err != nil {
// 		return errors.New("failed to update user")
// 	}

// 	return nil
// }
