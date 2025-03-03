package district

// import (
// 	"tbvAssistant/database"
// 	"tbvAssistant/dto/admin/district"
// 	"tbvAssistant/entity"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// )

// // @Summary edit district
// // @Description edit district
// // @Tags admin
// // @Accept json
// // @Param Authorization header string true "Authentication header"
// // @Param admin body district.EditDistrictReqDto true "Update data of District"
// // @Produce json
// // @Success 200 {object} district.EditDistrictResDto
// // @Router /admin/districts/edit-district [put]
// func EditDistrictDulicate(c *fiber.Ctx) error {
// 	var (
// 		districtColl = database.GetCollection("district")
// 		userColl     = database.GetCollection("user") 
// 		data         district.EditDistrictReqDto
// 	)

// 	if err := c.BodyParser(&data); err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(district.EditDistrictResDto{
// 			Status:  false,
// 			Message: "Invalid request: " + err.Error(),
// 		})
// 	}

// 	// Fetch Old District Data
// 	filter := bson.M{"_id": data.DistrictId}
// 	var districtData entity.DistrictEntity
// 	if err := districtColl.FindOne(ctx, filter).Decode(&districtData); err != nil {
// 		return c.Status(fiber.StatusNotFound).JSON(district.EditDistrictResDto{
// 			Status:  false,
// 			Message: "District not found: " + err.Error(),
// 		})
// 	}

// 	// Get Old & New Stores
// 	oldStores := districtData.Stores
// 	newStores := data.StoreIds

// 	// Get Old & New District Managers
// 	oldDistrictManagers, err := fetchOldDistrictManagersByStores(districtData.Stores)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(district.EditDistrictResDto{
// 			Status:  false,
// 			Message: "failed to get old district managers",
// 		})
// 	}
// 	newDistrictManagers := data.DistrictManagers

// 	// Find stores to remove (old - common)
// 	storesToRemove := getDifference(oldStores, newStores)
// 	// Find stores to add (new - common)
// 	storesToAdd := getDifference(newStores, oldStores)
// 	// Common stores
// 	commonStores := getIntersection(oldStores, newStores)

// 	session, err := database.GetMongoClient().StartSession()
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(district.EditDistrictResDto{
// 			Status:  false,
// 			Message: "Failed to start session",
// 		})
// 	}
// 	defer session.EndSession(ctx)

// 	callback := func(sessCtx mongo.SessionContext) (any, error) {

// 		// Step 1: Remove old stores from old district managers
// 		_, err := userColl.UpdateMany(sessCtx, bson.M{
// 			"_id": bson.M{"$in": oldDistrictManagers},
// 		}, bson.M{
// 			"$pull": bson.M{
// 				"districtManager.stores":    bson.M{"$in": storesToRemove},
// 				"districtManager.districts": data.DistrictId,
// 			},
// 		})
// 		if err != nil {
// 			return nil, err
// 		}

// 		// Step 2: Add new stores to new district managers
// 		_, err = userColl.UpdateMany(sessCtx, bson.M{
// 			"_id": bson.M{"$in": newDistrictManagers},
// 		}, bson.M{
// 			"$addToSet": bson.M{
// 				"districtManager.stores":    bson.M{"$each": storesToAdd},
// 				"districtManager.districts": data.DistrictId,
// 			},
// 		})
// 		if err != nil {
// 			return nil, err
// 		}

// 		// Step 3: Update common stores (remove old first, then add new)
// 		_, err = userColl.UpdateMany(sessCtx, bson.M{
// 			"_id": bson.M{"$in": commonStores},
// 		}, bson.M{
// 			"$pull": bson.M{"districtManager.stores": bson.M{"$in": storesToRemove}},
// 		})
// 		if err != nil {
// 			return nil, err
// 		}

// 		_, err = userColl.UpdateMany(sessCtx, bson.M{
// 			"_id": bson.M{"$in": commonStores},
// 		}, bson.M{
// 			"$addToSet": bson.M{"districtManager.stores": bson.M{"$each": storesToAdd}},
// 		})
// 		if err != nil {
// 			return nil, err
// 		}

// 		// Step 4: Update District Collection
// 		_, err = districtColl.UpdateOne(sessCtx, bson.M{"_id": data.DistrictId}, bson.M{
// 			"$pull": bson.M{"stores": bson.M{"$in": storesToRemove}}, // Remove old stores
// 		})
// 		if err != nil {
// 			return nil, err
// 		}

// 		_, err = districtColl.UpdateOne(sessCtx, bson.M{"_id": data.DistrictId}, bson.M{
// 			"$addToSet": bson.M{"stores": bson.M{"$each": storesToAdd}}, // Add new stores
// 		})
// 		if err != nil {
// 			return nil, err
// 		}

// 		return nil, nil
// 	}

// 	_, err = session.WithTransaction(ctx, callback)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(district.EditDistrictResDto{
// 			Status:  false,
// 			Message: "Transaction failed: " + err.Error(),
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(district.EditDistrictResDto{
// 		Status:  true,
// 		Message: "District updated successfully",
// 	})
// }

// // Utility functions to get difference and intersection of arrays
// func getDifference(a, b []primitive.ObjectID) []primitive.ObjectID {
// 	if len(a) == 0 {
// 		return []primitive.ObjectID{}
// 	}
// 	m := make(map[primitive.ObjectID]bool)
// 	for _, v := range b {
// 		m[v] = true
// 	}
// 	var diff []primitive.ObjectID
// 	for _, v := range a {
// 		if !m[v] {
// 			diff = append(diff, v)
// 		}
// 	}
// 	return diff
// }


// func getIntersection(a, b []primitive.ObjectID) []primitive.ObjectID {
// 	if len(a) == 0 || len(b) == 0 {
// 		return []primitive.ObjectID{}
// 	}
// 	m := make(map[primitive.ObjectID]bool)
// 	for _, v := range a {
// 		m[v] = true
// 	}
// 	var common []primitive.ObjectID
// 	for _, v := range b {
// 		if m[v] {
// 			common = append(common, v)
// 		}
// 	}
// 	return common
// }

// func fetchOldDistrictManagersByStores(userStoreIds []primitive.ObjectID) ([]primitive.ObjectID, error) {
// 	userColl := database.GetCollection("user")

// 	if len(userStoreIds) == 0 {
// 		return []primitive.ObjectID{}, nil
// 	}

// 	cursor, err := userColl.Find(ctx, bson.M{"districtManager.stores": bson.M{"$in": userStoreIds}})
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer cursor.Close(ctx)

// 	var users []entity.VeryUserEntity
// 	if err := cursor.All(ctx, &users); err != nil {
// 		return nil, err
// 	}

// 	var districtManagerIds []primitive.ObjectID
// 	for _, user := range users {
// 		districtManagerIds = append(districtManagerIds, user.Id)
// 	}

// 	if len(districtManagerIds) == 0 {
// 		return []primitive.ObjectID{}, nil
// 	}

// 	return districtManagerIds, nil
// }
