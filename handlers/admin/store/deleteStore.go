package storeHandlers

import (
	"errors"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary delete Store
// @Description delete Store
// @Tags customer authorization
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param storeId query string true "storeId"
// @Produce json
// @Success 200 {object} customerAuth.UpdateCustomerResDto
// @Router /admin/stores/delete-store [delete]
func DeleteStore(c *fiber.Ctx) error {
	var (
		storeColl = database.GetCollection("store")
		storeId   = c.Query("storeId", "")
	)

	storeObjId, err := primitive.ObjectIDFromHex(storeId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Failed to convert ObjectId",
		})
	}

	filter := bson.M{"_id": storeObjId}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
		},
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (any, error) {
		updateRes, err := storeColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to delete store")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("store not found")
		}

		districtFilter := bson.M{
			"stores": storeObjId,
		}

		districtUpdate := bson.M{
			"$pull": bson.M{
				"stores": storeObjId,
			},
		}

		_, err = database.GetCollection("district").UpdateOne(sessCtx, districtFilter, districtUpdate)
		if err != nil {
			return nil, errors.New("failed to update district")
		}

		userFilter := bson.M{
			"$or": []bson.M{
				{"dealer.stores": storeObjId},
				{"masterAgent.stores": storeObjId},
				{"masterAgentRepresentative.stores": storeObjId},
				{"districtManager.stores": storeObjId},
				{"storeManager.stores": storeObjId},
				{"storeAssistantManager.stores": storeObjId},
				{"storeAssociate.stores": storeObjId},
				{"operation.stores": storeObjId},
			},
		}

		userUpdate := bson.M{
			"$pull": bson.M{
				"dealer.stores":                    storeObjId,
				"masterAgentRepresentative.stores": storeObjId,
				"masterAgent.stores":               storeObjId,
				"districtManager.stores":           storeObjId,
				"storeManager.stores":              storeObjId,
				"storeAssistantManager.stores":     storeObjId,
				"storeAssociate.stores":            storeObjId,
				"operation.stores":                 storeObjId,
			},
		}

		_, err = database.GetCollection("user").UpdateMany(sessCtx, userFilter, userUpdate)
		if err != nil && err != mongo.ErrNoDocuments {
			return nil, errors.New("failed to update user")
		}

		inboxFilter := bson.M{
			"stores": storeObjId,
		}

		inboxUpdate := bson.M{
			"$pull": bson.M{
				"stores": storeObjId,
			},
		}

		_, err = database.GetCollection("inbox").UpdateMany(sessCtx, inboxFilter, inboxUpdate)
		if err != nil && err != mongo.ErrNoDocuments {
			return nil, errors.New("failed to update inbox" + err.Error())
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.UpdateCustomerResDto{
		Status:  true,
		Message: "Store deleted successfully",
	})
}
