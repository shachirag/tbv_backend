package newScripts

import (
	"fmt"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddDinInDealer(c *fiber.Ctx) error {
	var userColl = database.GetCollection("sale")

	cursor, err := userColl.Find(c.Context(), bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "failed to fetch dealers",
		})
	}
	defer cursor.Close(c.Context())

	type dealer struct {
		ID primitive.ObjectID `bson:"_id"`
	}

	var dealers []dealer
	if err := cursor.All(c.Context(), &dealers); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "failed to parse dealers",
		})
	}

	for _, d := range dealers {
		otpRepId := utils.Generate6DigitOtp()

		_, err := userColl.UpdateByID(c.Context(), d.ID, bson.M{
			"$set": bson.M{"repId": otpRepId},
		})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
				Status:  false,
				Message: fmt.Sprintf("failed to update din for user %s", d.ID),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
		Status:  true,
		Message: "DINs assigned successfully to all dealers",
	})
}
