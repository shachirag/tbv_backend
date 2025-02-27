package district

import (
	"errors"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/district"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary edit district
// @Description edit district
// @Tags admin
// @Accept json
// @Param Authorization header string true "Authentication header"
// @Param admin body district.EditDistrictReqDto true "Update data of District"
// @Produce json
// @Success 200 {object} district.EditDistrictResDto
// @Router /admin/districts/edit-district [put]
func EditDistrict(c *fiber.Ctx) error {
	var (
		districtColl = database.GetCollection("district")
		userColl     = database.GetCollection("user")
		data         district.EditDistrictReqDto
	)

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(district.EditDistrictResDto{
			Status:  false,
			Message: "Invalid request: " + err.Error(),
		})
	}

	filter := bson.M{"_id": data.DistrictId}
	var districtData entity.DistrictEntity
	if err := districtColl.FindOne(ctx, filter).Decode(&districtData); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(district.EditDistrictResDto{
			Status:  false,
			Message: "District not found: " + err.Error(),
		})
	}

	storeMap := make(map[primitive.ObjectID]bool)
	for _, id := range data.RemoveStoreIds {
		storeMap[id] = true
	}

	var filteredAddStores []primitive.ObjectID
	for _, id := range data.AddStoreIds {
		if !storeMap[id] {
			filteredAddStores = append(filteredAddStores, id)
		}
	}

	data.AddStoreIds = filteredAddStores

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.EditDistrictResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		var districtOps []mongo.WriteModel
		var userOps []mongo.WriteModel

		if len(data.AddStoreIds) > 0 {
			districtOps = append(districtOps, mongo.NewUpdateOneModel().
				SetFilter(filter).
				SetUpdate(bson.M{
					"$addToSet": bson.M{"stores": bson.M{"$each": data.AddStoreIds}},
					"$set":      bson.M{"name": data.Name, "updatedAt": time.Now().UTC()},
				}).
				SetUpsert(false),
			)
		}

		if len(data.RemoveStoreIds) > 0 {
			districtOps = append(districtOps, mongo.NewUpdateOneModel().
				SetFilter(filter).
				SetUpdate(bson.M{
					"$pull": bson.M{"stores": bson.M{"$in": data.RemoveStoreIds}},
					"$set":  bson.M{"updatedAt": time.Now().UTC()},
				}).
				SetUpsert(false),
			)
		}

		if len(districtOps) > 0 {
			_, err := districtColl.BulkWrite(sessCtx, districtOps, options.BulkWrite().SetOrdered(false))
			if err != nil {
				return nil, errors.New("district update failed: " + err.Error())
			}
		}

		if len(userOps) > 0 {
			_, err := userColl.BulkWrite(sessCtx, userOps, options.BulkWrite().SetOrdered(false))
			if err != nil {
				return nil, errors.New("user update failed: " + err.Error())
			}
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.EditDistrictResDto{
			Status:  false,
			Message: "Transaction failed: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(district.EditDistrictResDto{
		Status:  true,
		Message: "District updated successfully",
	})
}
