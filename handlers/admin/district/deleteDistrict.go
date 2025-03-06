package district

import (
	"errors"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/district"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary delete district
// @Description delete district
// @Tags admin
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param districtId query string true "districtId"
// @Produce json
// @Success 200 {object} district.DeleteDistrictResDto
// @Router /admin/districts/delete-district [delete]
func DeleteDistrict(c *fiber.Ctx) error {
	var (
		districtColl = database.GetCollection("district")
		districtId   = c.Query("districtId", "")
	)

	districtObjId, err := primitive.ObjectIDFromHex(districtId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.DeleteDistrictResDto{
			Status:  false,
			Message: "Failed to convert ObjectId",
		})
	}

	filter := bson.M{"_id": districtObjId}
	var districtData entity.DistrictEntity
	err = database.GetCollection("district").FindOne(ctx, filter).Decode(&districtData)
	if err != nil {
		return c.Status(500).JSON(district.DeleteDistrictResDto{
			Status:  false,
			Message: "Failed to get district data: " + err.Error(),
		})
	}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
		},
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.DeleteDistrictResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (any, error) {
		updateRes, err := districtColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to delete district")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("district not found")
		}

		userFilter := bson.M{
			"districtManager.districts": districtObjId,
		}

		userUpdate := bson.M{
			"$pull": bson.M{
				// "districtManager.stores": bson.M{"$in": districtData.Stores},
				"districtManager.districts": districtObjId,
			},
		}

		_, err = database.GetCollection("user").UpdateMany(sessCtx, userFilter, userUpdate)
		if err != nil && err != mongo.ErrNoDocuments {
			return nil, errors.New("failed to update user")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.DeleteDistrictResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(district.DeleteDistrictResDto{
		Status:  true,
		Message: "District deleted successfully",
	})
}
