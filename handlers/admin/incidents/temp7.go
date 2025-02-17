package incidentsHandlers

import (
	"context"
	"fmt"
	"tbvAssistant/database"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// UpdateDealerIDsInStores updates the dealer.id field in the stores collection
func UpdateDealerIDsInStores(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	userColl := database.GetCollection("users")
	storeColl := database.GetCollection("stores")
	var stores []entity.VeryNewStoreEntity

	// Fetch all stores that have a dealer.firstName field
	cursor, err := storeColl.Find(ctx, bson.M{"dealer.firstName": bson.M{"$exists": true}})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch stores: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &stores); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to decode stores: " + err.Error(),
		})
	}

	// Iterate over stores and update dealer IDs
	for _, store := range stores {
		dealerFirstName := store.Dealer.FirstName
		if dealerFirstName == "" {
			fmt.Println("error" + err.Error())
			// continue // Skip if no firstName

		}

		// Find dealer's ID from users collection
		var dealer entity.VeryUserEntity
		err := userColl.FindOne(ctx, bson.M{"dealer.firstName": dealerFirstName, "role": "dealer"}).Decode(&dealer)
		if err != nil {
			fmt.Println("Dealer not found for firstName:", dealerFirstName)
			// continue
		}

		// Update store with dealer ID
		filter := bson.M{"_id": store.Id}
		update := bson.M{"$set": bson.M{"dealer.id": dealer.Id}}

		res, err := storeColl.UpdateOne(ctx, filter, update)
		if err != nil {
			fmt.Println("Error updating store for dealer:", dealerFirstName, "Error:", err)
		} else {
			fmt.Println("Updated store:", store.Id, "Matched:", res.MatchedCount, "Modified:", res.ModifiedCount)
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Dealer IDs updated successfully in stores collection",
	})
}
