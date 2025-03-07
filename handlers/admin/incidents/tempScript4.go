package incidentsHandlers

import (
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// UpdateStoreIds updates the stores field for users with role 'dealer' based on store records
func UpdateStoreIds(c *fiber.Ctx) error {

	userColl := database.GetCollection("usersTest")
	storeColl := database.GetCollection("storesTest")

	// Step 1: Find users with role "dealer"
	filter := bson.M{"role": "masterAgent"}
	cursor, err := userColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "Failed to fetch dealers: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var dealers []entity.VeryUserEntity
	if err := cursor.All(ctx, &dealers); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "Failed to decode dealers: " + err.Error(),
		})
	}

	if len(dealers) == 0 {
		return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
			Status:  true,
			Message: "No dealers found to update",
		})
	}

	// Step 2: Map dealer IDs to store IDs
	dealerStoreMap := make(map[primitive.ObjectID][]primitive.ObjectID)

	for _, dealer := range dealers {
		storeFilter := bson.M{"masterAgent.id": dealer.Id} // Find stores linked to dealer
		storeCursor, err := storeColl.Find(ctx, storeFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
				Status:  false,
				Message: "Failed to fetch stores: " + err.Error(),
			})
		}
		defer storeCursor.Close(ctx)

		var stores []entity.VeryNewStoreEntityOld
		if err := storeCursor.All(ctx, &stores); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
				Status:  false,
				Message: "Failed to decode stores: " + err.Error(),
			})
		}

		for _, store := range stores {
			dealerStoreMap[dealer.Id] = append(dealerStoreMap[dealer.Id], store.Id)
		}
	}

	// Step 3: Update users with the store IDs
	var bulkUpdates []mongo.WriteModel
	for dealerID, storeIDs := range dealerStoreMap {
		update := bson.M{"$set": bson.M{"masterAgent.stores": storeIDs}}
		bulkUpdates = append(bulkUpdates, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": dealerID}).
			SetUpdate(update))
	}

	if len(bulkUpdates) > 0 {
		_, err = userColl.BulkWrite(ctx, bulkUpdates, options.BulkWrite().SetOrdered(false))
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
				Status:  false,
				Message: "Failed to update dealers' stores: " + err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
		Status:  true,
		Message: "Dealer store assignments updated successfully",
	})
}
