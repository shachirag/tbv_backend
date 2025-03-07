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

func MakeUserObjectIdInSaleCollection(c *fiber.Ctx) error {
	var saleColl = database.GetCollection("sale")

	filter := bson.M{}

	cursor, err := saleColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to fetch sales: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var bulkOps []mongo.WriteModel

	for cursor.Next(ctx) {
		var sale entity.OldSalesEntity
		if err := cursor.Decode(&sale); err != nil {
			continue
		}

		objectID, err := primitive.ObjectIDFromHex(sale.User.Id)
		if err != nil {
			continue
		}

		update := mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": sale.Id}).
			SetUpdate(bson.M{"$set": bson.M{"user.id": objectID}})

		bulkOps = append(bulkOps, update)
	}

	_, err = saleColl.BulkWrite(ctx, bulkOps)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to update sales: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
		Status:  true,
		Message: "Success",
	})
}
