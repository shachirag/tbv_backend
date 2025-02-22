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
			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
		case "masterAgent":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
		case "districtManager":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
		case "storeManager":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
		case "storeAssistantManager":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
		case "storeAssociate":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
		case "operation":
			updateErr = updateUserData(sessCtx, inboxData.UserId, data.Role, data.Status, middlewareData)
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
		// err = utils.SendInvitationUrlEmail(userEntity.Login.Email, os.Getenv("WEBSITE_URL"))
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

func updateUserData(ctx context.Context, id primitive.ObjectID, role string, status string, middlewareData middleware.MiddlwareDto) error {
	filter := bson.M{"_id": id}

	update := bson.M{}
	if status == "accepted" {
		update = bson.M{
			"$set": bson.M{
				"status.registration.isRegistered":                true,
				"status.registration.registrationRequestStatus":   status,
				"status.registration.registrationAcceptedBy.id":   middlewareData.Id,
				"status.registration.registrationAcceptedBy.role": middlewareData.Role,
			},
		}
	} else if status == "rejected" {

		update = bson.M{
			"$set": bson.M{
				"status.registration.registrationRequestStatus": status,
			},
		}
	} else {
		return errors.New("invalid status")
	}

	_, err := database.GetCollection("user").UpdateOne(ctx, filter, update)
	if err != nil {
		return errors.New("failed to update user")
	}

	return nil
}
