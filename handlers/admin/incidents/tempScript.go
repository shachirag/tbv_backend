package incidentsHandlers

import (
	"context"
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TempUpdateIncident(c *fiber.Ctx) error {
	var (
		tempColl = database.GetCollection("stores")
		ctx      = context.Background()
	)

	// Step 1: Fetch all records with twsNumber
	cursor, err := tempColl.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "Failed to fetch records: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	// Step 2: Identify duplicate twsNumbers
	type Record struct {
		ID    primitive.ObjectID `bson:"_id"`
		TspId int64              `bson:"tspId"`
	}

	var records []Record
	if err := cursor.All(ctx, &records); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "Error reading records: " + err.Error(),
		})
	}

	uniqueRecords := make(map[int64]primitive.ObjectID) // Map to store unique twsNumbers and their IDs
	var idsToDelete []primitive.ObjectID

	for _, record := range records {
		if _, exists := uniqueRecords[record.TspId]; exists {
			// If twsNumber already exists, mark this ID for deletion
			idsToDelete = append(idsToDelete, record.ID)
		} else {
			// Otherwise, add it to the map
			uniqueRecords[record.TspId] = record.ID
		}
	}

	// Step 3: Delete duplicate records
	if len(idsToDelete) > 0 {
		_, err := tempColl.DeleteMany(ctx, bson.M{"_id": bson.M{"$in": idsToDelete}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
				Status:  false,
				Message: "Failed to delete duplicates: " + err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
		Status:  true,
		Message: "Duplicate records removed successfully",
	})
}
