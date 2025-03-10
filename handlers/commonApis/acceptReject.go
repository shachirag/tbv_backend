package commonApis

import (
	"context"
	"errors"
	"os"
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"tbvAssistant/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary accept or reject request
// @Description accept or reject request
// @Tags commonApis
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
//
// @Param admin body dealer.AcceptRejectInvitationReqDto true "Update data of Incident"
// @Produce json
// @Success 200 {object} dealer.AcceptRejectInvitationResDto
// @Router /customerAdmin/common/acceptOrRejectRequest [post]
func AcceptOrRejectRequest(c *fiber.Ctx) error {
	var (
		data dealer.AcceptRejectInvitationReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)

	var inboxData entity.InboxEntity

	inboxColl := database.GetCollection("inbox")

	err = inboxColl.FindOne(ctx, bson.M{"_id": data.RequestId}).Decode(&inboxData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(dealer.AcceptRejectInvitationResDto{
				Status:  false,
				Message: "inbox not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: "Failed to fetch inbox from MongoDB: " + err.Error(),
		})
	}

	var userEntity entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": inboxData.UserId}).Decode(&userEntity)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
				Status:  false,
				Message: "User not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: "Internal Server Error",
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
		var updateErr error
		switch data.Role {
		case "dealer":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data, middlewareData)
		case "masterAgentRepresentative":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data, middlewareData)
		case "districtManager":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data, middlewareData)
		case "storeManager":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data, middlewareData)
		case "storeAssistantManager":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data, middlewareData)
		case "storeAssociate":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data, middlewareData)
		case "operation":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data, middlewareData)
		default:
			return nil, errors.New("invalid role")
		}
		if updateErr != nil {
			return nil, updateErr
		}

		inboxFilter := bson.M{
			"_id": data.RequestId,
		}

		inboxUpdate := bson.M{
			"$set": bson.M{
				"status": data.Status,
			},
		}

		_, err := database.GetCollection("inbox").UpdateOne(sessCtx, inboxFilter, inboxUpdate)
		if err != nil {
			return nil, errors.New("failed to update inbox" + err.Error())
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

	if data.Status == "accepted" {
		// err = utils.SendApprovedRequestEmail(userEntity.Login.Email, "User", data.Role)
		// if err != nil {
		// 	return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
		// 		Status:  false,
		// 		Message: "Invitation accepted, but failed to send email: " + err.Error(),
		// 	})
		// }

		_, sendErr := utils.SendEmail(userEntity.Login.Email, os.Getenv("WEBSITE_URL"))
		if sendErr != nil {
			return c.Status(500).JSON(dealer.AcceptRejectInvitationResDto{
				Status:  false,
				Message: "Internal server error, while sending email: " + sendErr.Error(),
			})
		}
	}

	message := ""
	if data.Status == "accepted" {
		message = "invitation accepted"
	} else {
		message = "invitation rejected"
	}

	return c.Status(fiber.StatusOK).JSON(dealer.AcceptRejectInvitationResDto{
		Status:  true,
		Message: message,
	})
}
func updateUserData(ctx context.Context, id primitive.ObjectID, data dealer.AcceptRejectInvitationReqDto, middlewareData middleware.MiddlwareDto) error {
	filter := bson.M{"_id": id}

	var userData entity.VeryUserEntity
	err := database.GetCollection("user").FindOne(ctx, filter).Decode(&userData)
	if err != nil {
		return errors.New("failed to get user: " + err.Error())
	}

	update := bson.M{"$set": bson.M{}}

	update["$set"].(bson.M)["status.registration.registrationRequestStatus"] = data.Status
	update["$set"].(bson.M)["permissions"] = mapPermissionsAcceptReject(data.Perimssions)

	if data.Status == "accepted" {
		switch data.Role {
		case "dealer":
			update["$set"].(bson.M)["dealer.stores"] = data.StoreIds
			update["$set"].(bson.M)["status.registration.isRegistered"] = true
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.id"] = middlewareData.Id
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.role"] = middlewareData.Role
			update["$set"].(bson.M)["dealer.contactEmails"] = userData.Dealer.ContactEmails
		case "masterAgentRepresentative":
			update["$set"].(bson.M)["masterAgentRepresentative.stores"] = data.StoreIds
			update["$set"].(bson.M)["status.registration.isRegistered"] = true
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.id"] = middlewareData.Id
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.role"] = middlewareData.Role
		case "districtManager":
			update["$set"].(bson.M)["districtManager.stores"] = data.StoreIds
			update["$set"].(bson.M)["districtManager.districts"] = data.DistrictIds
			update["$set"].(bson.M)["status.registration.isRegistered"] = true
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.id"] = middlewareData.Id
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.role"] = middlewareData.Role
		case "storeManager":
			update["$set"].(bson.M)["storeManager.stores"] = data.StoreIds
			update["$set"].(bson.M)["status.registration.isRegistered"] = true
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.id"] = middlewareData.Id
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.role"] = middlewareData.Role
		case "storeAssistantManager":
			update["$set"].(bson.M)["storeAssistantManager.stores"] = data.StoreIds
			update["$set"].(bson.M)["status.registration.isRegistered"] = true
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.id"] = middlewareData.Id
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.role"] = middlewareData.Role
		case "storeAssociate":
			update["$set"].(bson.M)["storeAssociate.stores"] = data.StoreIds
			update["$set"].(bson.M)["status.registration.isRegistered"] = true
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.id"] = middlewareData.Id
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.role"] = middlewareData.Role
		case "operation":
			update["$set"].(bson.M)["operation.stores"] = data.StoreIds
			update["$set"].(bson.M)["status.registration.isRegistered"] = true
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.id"] = middlewareData.Id
			update["$set"].(bson.M)["status.registration.registrationAcceptedBy.role"] = middlewareData.Role
		default:
			return errors.New("invalid role")
		}

	} else if data.Status == "rejected" {
		update["$set"].(bson.M)["status.registration.registrationRequestStatus"] = data.Status
		if userData.Dealer != nil {
			update["$set"].(bson.M)["dealer.contactEmails"] = userData.Dealer.ContactEmails
		}

	} else {
		return errors.New("invalid status")
	}

	_, err = database.GetCollection("user").UpdateOne(ctx, filter, update)
	if err != nil {
		return errors.New("failed to update user: " + err.Error())
	}

	return nil
}

func mapPermissionsAcceptReject(entityPermissions *[]dealer.PermissionsData) *[]entity.PermissionsData {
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
