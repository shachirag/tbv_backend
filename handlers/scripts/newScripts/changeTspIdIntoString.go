package newScripts

import (
	"fmt"
	"log"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func TspIdIntoString(c *fiber.Ctx) error {
	var storesColl = database.GetCollection("storesTest")

	// Step 1: Find all documents where tspId is an integer
	cursor, err := storesColl.Find(ctx, bson.M{})
	if err != nil {
		log.Println("Failed to fetch documents:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to fetch documents",
		})
	}
	defer cursor.Close(ctx)

	var bulkOps []mongo.WriteModel
	count := 0

	// Step 2: Iterate over documents, convert tspId to string, and prepare bulk updates
	for cursor.Next(ctx) {
		var doc bson.M
		if err := cursor.Decode(&doc); err != nil {
			log.Println("Failed to decode document:", err)
			continue
		}

		// Get tspId and convert it to string
		tspId, ok := doc["tspId"].(int64) // Ensure it's an int32
		if !ok {
			continue
		}
		tspIdStr := fmt.Sprintf("%d", tspId) // Convert to string

		// Create an update operation
		update := mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": doc["_id"]}).
			SetUpdate(bson.M{"$set": bson.M{"tspId": tspIdStr}})

		bulkOps = append(bulkOps, update)
		count++
	}

	// Step 3: Perform bulk update
	if len(bulkOps) > 0 {
		_, err = storesColl.BulkWrite(ctx, bulkOps)
		if err != nil {
			log.Println("Failed to update tspId:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
				Status:  false,
				Message: "Failed to update tspId",
			})
		}
	}

	log.Printf("Successfully updated %d documents.\n", count)

	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
		Status:  true,
		Message: fmt.Sprintf("Successfully updated tspId for %d documents.", count),
	})
}
