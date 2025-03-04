package websiteUsersHandlers

import (
	"errors"
	"tbvAssistant/database"
	websiteUsers "tbvAssistant/dto/admin/websiteUsers"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary delete user
// @Description delete user
// @Tags admin
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param userId query string false "userId"
// @Produce json
// @Success 200 {object} websiteUsers.DeleteUserRes
// @Router /admin/websiteUsers/delete-user [delete]
func DeleteUser(c *fiber.Ctx) error {

	var (
		customerColl = database.GetCollection("user")
		customer     entity.UserEntity
	)

	userId := c.Query("userId", "")
	if userId == "" {
		return c.Status(fiber.StatusNotFound).JSON(websiteUsers.DeleteUserRes{
			Status:  false,
			Message: "userId is mandatory",
		})
	}

	userObjId, err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(websiteUsers.DeleteUserRes{
			Status:  false,
			Message: "failed to covert object Id",
		})
	}

	filter := bson.M{"_id": userObjId}
	result := customerColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(websiteUsers.DeleteUserRes{
				Status:  false,
				Message: "customer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.DeleteUserRes{
			Status:  false,
			Message: "internal server error ",
		})
	}

	err = result.Decode(&customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.DeleteUserRes{
			Status:  false,
			Message: "Failed to decode customer data: " + err.Error(),
		})
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.DeleteUserRes{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		_, err = customerColl.DeleteOne(ctx, filter)
		if err != nil {
			return nil, errors.New("failed to delete user")
		}

		incidentFilter := bson.M{"userId": userObjId, "isDeleted": false}
		_, err = database.GetCollection("incident").DeleteMany(ctx, incidentFilter)
		if err != nil {
			return nil, errors.New("failed to delete incidents")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.DeleteUserRes{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(websiteUsers.DeleteUserRes{
		Status:  true,
		Message: "deleted successfully",
	})
}
