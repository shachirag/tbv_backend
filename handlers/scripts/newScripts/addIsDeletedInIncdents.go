package newScripts

import (
	"context"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

var ctx = context.Background()

func AddIsDeletedInIncident(c *fiber.Ctx) error {
	var incidentColl = database.GetCollection("usersTest")

	_, err := incidentColl.UpdateMany(ctx, bson.M{}, bson.M{"$unset": bson.M{"permissions": ""}})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "failed to update incidents",
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
		Status:  true,
		Message: "Success",
	})
}
