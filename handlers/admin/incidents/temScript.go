package incidentsHandlers

import (
	"context"
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// UpdateDealerZipCodes ensures all dealer store zip codes are 5 digits
func RemovePermissions(c *fiber.Ctx) error {
	var (
		tempColl = database.GetCollection("users")
		ctx      = context.Background()
	)

	// Filter to get all users with role "dealer" and stores with 4-digit zip codes
	filter := bson.M{
		"role": "dealer",
	}

	update := bson.M{
		"$unset": bson.M{
			"permissions": "",
		},
	}

	_, err := tempColl.UpdateMany(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "Failed to update incident data in MongoDB: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
		Status:  true,
		Message: "Dealer store zip codes updated successfully",
	})
}
