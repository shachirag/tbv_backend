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
		userColl = database.GetCollection("user")
		userId   = c.Query("userId", "")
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

	if userData.Role == "masterAgent" && userData.MasterAgent != nil && len(userData.MasterAgent.Stores) > 0 {
		return c.Status(fiber.StatusForbidden).JSON(commonApis.DeleteUserResDto{
			Status:  false,
			Message: "Cannot delete Master Agent as they have associated stores",
		})
	}

	if userData.Role == "dealer" && userData.Dealer != nil && len(userData.Dealer.Stores) > 0 {
		return c.Status(fiber.StatusForbidden).JSON(commonApis.DeleteUserResDto{
			Status:  false,
			Message: "Cannot delete Dealer as they have associated stores",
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
		updateRes, err := userColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to delete user")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("user not found")
		}

		if userData.Role == "dealer" {
			if userData.Dealer != nil {
				storeUpdateFilter := bson.M{
					"$or": []bson.M{
						{"districtManager.stores": bson.M{"$in": userData.Dealer.Stores}},
						{"storeManager.stores": bson.M{"$in": userData.Dealer.Stores}},
						{"masterAgent.stores": bson.M{"$in": userData.Dealer.Stores}},
						{"masterAgentRepresentative.stores": bson.M{"$in": userData.Dealer.Stores}},
						{"storeAssistantManager.stores": bson.M{"$in": userData.Dealer.Stores}},
						{"storeAssociate.stores": bson.M{"$in": userData.Dealer.Stores}},
						{"operation.stores": bson.M{"$in": userData.Dealer.Stores}},
					},
				}

				userUpdate := bson.M{
					"$set": bson.M{
						"status.isDeleted": true,
					},
				}

				_, err = database.GetCollection("user").UpdateMany(sessCtx, storeUpdateFilter, userUpdate)
				if err != nil {
					return nil, errors.New("failed to delete associated users")
				}
			}

			districtFilter := bson.M{
				"dealerId": userData.Id,
			}

			districtUpdate := bson.M{
				"$set": bson.M{
					"isDeleted": true,
				},
			}

			_, err = database.GetCollection("district").UpdateMany(sessCtx, districtFilter, districtUpdate)
			if err != nil {
				return nil, errors.New("failed to delete users from district collection")
			}
		}

		if userData.Role == "masterAgent" {
			masterAgentRepresentativeFilter := bson.M{
				"masterAgentRepresentative.masterAgentId": userObjId,
			}

			masterAgentRepresentativeUpdate := bson.M{
				"$set": bson.M{
					"status.isDeleted": true,
				},
			}

			_, err = userColl.UpdateMany(sessCtx, masterAgentRepresentativeFilter, masterAgentRepresentativeUpdate)
			if err != nil {
				return nil, errors.New("failed to delete user")
			}
		}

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
