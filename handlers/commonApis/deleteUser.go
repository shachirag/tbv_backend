package commonApis

import (
	"errors"
	"tbvAssistant/database"
	commonApis "tbvAssistant/dto/admin/commonApis"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary delete user
// @Description delete user
// @Tags commonApis
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param userId query string true "userId"
// @Produce json
// @Success 200 {object} commonApis.DeleteUserResDto
// @Router /customerAdmin/common/delete-user [delete]
func DeleteUser(c *fiber.Ctx) error {
	var (
		districtColl = database.GetCollection("user")
		userId       = c.Query("userId", "")
	)

	userObjId, err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.DeleteUserResDto{
			Status:  false,
			Message: "Failed to convert ObjectId",
		})
	}

	filter := bson.M{"_id": userObjId}
	var userData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, filter).Decode(&userData)
	if err != nil {
		return c.Status(500).JSON(commonApis.DeleteUserResDto{
			Status:  false,
			Message: "Failed to get user data: " + err.Error(),
		})
	}

	update := bson.M{
		"$set": bson.M{
			"status.isDeleted": true,
		},
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.DeleteUserResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		updateRes, err := districtColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to delete user")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("user not found")
		}

		// if userData.Role == "masterAgent" {
		// 	storeFilter := bson.M{
		// 		"masterAgent.id": userObjId,
		// 	}

		// 	storeUpdate := bson.M{
		// 		"$set": bson.M{},
		// 	}

		// 	_, err := database.GetCollection("store").UpdateOne(sessCtx, filter, update)
		// 	if err != nil {
		// 		return nil, errors.New("failed to update user")
		// 	}

		// }

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.DeleteUserResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.DeleteUserResDto{
		Status:  true,
		Message: "Deleted successfully",
	})
}
