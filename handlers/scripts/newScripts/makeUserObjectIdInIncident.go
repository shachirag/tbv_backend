package newScripts

import (
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func MakeUserObjectIdInIncidentCollection(c *fiber.Ctx) error {
	var incidentColl = database.GetCollection("incident")

	filter := bson.M{}

	cursor, err := incidentColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to fetch incidents: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var bulkOps []mongo.WriteModel

	for cursor.Next(ctx) {
		var incident entity.IncidentEntity
		if err := cursor.Decode(&incident); err != nil {
			continue
		}

		objectID, err := primitive.ObjectIDFromHex(incident.UserId.Hex())
		if err != nil {
			continue
		}

		update := mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": incident.Id}).
			SetUpdate(bson.M{"$set": bson.M{"userId": objectID}})

		bulkOps = append(bulkOps, update)
	}

	_, err = incidentColl.BulkWrite(ctx, bulkOps)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to update incidents: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
		Status:  true,
		Message: "Success",
	})
}
