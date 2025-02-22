package district

import (
	"context"
	"errors"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/district"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary edit district
// @Description edit district
// @Tags admin
// @Accept json
// @Param Authorization header string true "Authentication header"
// @Param admin body district.EditDistrictReqDto true "Update data of Incident"
// @Produce json
// @Success 200 {object} district.EditDistrictResDto
// @Router /admin/districts/edit-district [put]
func EditDistrict(c *fiber.Ctx) error {
	var (
		districtColl = database.GetCollection("district")
		userColl     = database.GetCollection("user")
		data         district.EditDistrictReqDto
		ctx          = context.TODO()
	)

	// Parse request body
	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.EditDistrictResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Find existing district data
	filter := bson.M{"_id": data.DistrictId}
	var districtData entity.DistrictEntity
	if err := districtColl.FindOne(ctx, filter).Decode(&districtData); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.EditDistrictResDto{
			Status:  false,
			Message: "Failed to get district data: " + err.Error(),
		})
	}

	// Start MongoDB session for transaction
	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.EditDistrictResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		// Update district data
		update := bson.M{
			"$set": bson.M{
				"name":      data.Name,
				"stores":    data.StoreIds,
				"updatedAt": time.Now().UTC(),
			},
		}
		updateRes, err := districtColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to update district")
		}
		if updateRes.MatchedCount == 0 {
			return nil, errors.New("district not found")
		}

		// Find users who are district managers for this district
		userFilter := bson.M{"districtManager.districts": data.DistrictId}
		cursor, err := userColl.Find(sessCtx, userFilter)
		if err != nil {
			return nil, errors.New("failed to find district managers")
		}

		var districtManagers []entity.VeryUserEntity
		if err = cursor.All(sessCtx, &districtManagers); err != nil {
			return nil, errors.New("failed to parse district managers")
		}

		for _, user := range districtManagers {
			if user.DistrictManager == nil {
				continue
			}

			// Stores that should be removed
			storesToRemove := findStoresToRemove(user.DistrictManager.Stores, data.StoreIds)
			// Stores that should be added
			storesToAdd := findStoresToAdd(user.DistrictManager.Stores, data.StoreIds)

			updateQuery := bson.M{}

			if len(storesToRemove) > 0 {
				updateQuery["$pull"] = bson.M{
					"districtManager.stores": bson.M{"$in": storesToRemove},
				}
			}

			if len(storesToAdd) > 0 {
				updateQuery["$addToSet"] = bson.M{
					"districtManager.stores": bson.M{"$each": storesToAdd},
				}
			}

			if len(updateQuery) > 0 {
				_, err := userColl.UpdateOne(sessCtx, bson.M{"_id": user.Id}, updateQuery)
				if err != nil {
					return nil, errors.New("failed to update district manager stores")
				}
			}
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.EditDistrictResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(district.EditDistrictResDto{
		Status:  true,
		Message: "District updated successfully",
	})
}

// Find stores that need to be removed
func findStoresToRemove(existingStores, newStores []primitive.ObjectID) []primitive.ObjectID {
	storeMap := make(map[primitive.ObjectID]bool)
	for _, id := range newStores {
		storeMap[id] = true
	}

	var storesToRemove []primitive.ObjectID
	for _, id := range existingStores {
		if !storeMap[id] {
			storesToRemove = append(storesToRemove, id)
		}
	}
	return storesToRemove
}

// Find stores that need to be added
func findStoresToAdd(existingStores, newStores []primitive.ObjectID) []primitive.ObjectID {
	storeMap := make(map[primitive.ObjectID]bool)
	for _, id := range existingStores {
		storeMap[id] = true
	}

	var storesToAdd []primitive.ObjectID
	for _, id := range newStores {
		if !storeMap[id] {
			storesToAdd = append(storesToAdd, id)
		}
	}
	return storesToAdd
}

func removeUnlinkedStores(existingStores, newStores []primitive.ObjectID) []primitive.ObjectID {
	storeMap := make(map[primitive.ObjectID]bool)
	for _, id := range newStores {
		storeMap[id] = true
	}

	var filteredStores []primitive.ObjectID
	for _, id := range existingStores {
		if storeMap[id] {
			filteredStores = append(filteredStores, id)
		}
	}
	return filteredStores
}

// Ensure unique ObjectIDs in a slice
func uniqueObjectIDs(ids []primitive.ObjectID) []primitive.ObjectID {
	idMap := make(map[primitive.ObjectID]bool)
	var uniqueList []primitive.ObjectID

	for _, id := range ids {
		if !idMap[id] {
			idMap[id] = true
			uniqueList = append(uniqueList, id)
		}
	}
	return uniqueList
}
