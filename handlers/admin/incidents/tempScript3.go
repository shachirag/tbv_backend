package incidentsHandlers

import (
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func UpdateDealerPermissions(c *fiber.Ctx) error {
	var (
		tempColl = database.GetCollection("users")
	)

	filter := bson.M{
		"role": "masterAgent",
	}

	cursor, err := tempColl.Find(ctx, filter)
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

	// defaultPermissions := []bson.M{
	// 	{
	// 		"toolName":    "Sale Entry",
	// 		"tool":        "salesEntry",
	// 		"permissions": []string{"create", "update own TSP", "view", "delete own TSP"},
	// 	},
	// 	{
	// 		"toolName":    "Incident Reports",
	// 		"tool":        "incidentReports",
	// 		"permissions": []string{"create", "update own TSP", "view", "delete own TSP", "export"},
	// 	},
	// }

	defaultPermissions := []bson.M{
		{
			"toolName":    "Sale Entry",
			"tool":        "salesEntry",
			"permissions": []string{"view"},
		},
		{
			"toolName":    "Incident Reports",
			"tool":        "incidentReports",
			"permissions": []string{"view"},
		},
	}

	var bulkUpdates []mongo.WriteModel
	for _, dealer := range dealers {
		update := bson.M{
			"$set": bson.M{"permissions": defaultPermissions},
		}
		// update := bson.M{
		// 	"$unset": bson.M{
		// 		"masterAgent.contactEmails":  "",
		// 		"masterAgent.contactNumbers": "",
		// 		"stores":                     "",
		// 	},
		// }
		bulkUpdates = append(bulkUpdates, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": dealer.Id}).
			SetUpdate(update))
	}

	if len(bulkUpdates) > 0 {
		_, err = tempColl.BulkWrite(ctx, bulkUpdates, options.BulkWrite().SetOrdered(false))
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
				Status:  false,
				Message: "Failed to update dealer emails: " + err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
		Status:  true,
		Message: "Dealer permissions updated successfully",
	})
}
