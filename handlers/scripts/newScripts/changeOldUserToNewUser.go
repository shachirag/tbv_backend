package newScripts

import (
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func ChangeOldUserToNewUser(c *fiber.Ctx) error {
	var userColl = database.GetCollection("user")

	cursor, err := userColl.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
			Status:  false,
			Message: "Failed to fetch users",
		})
	}
	defer cursor.Close(ctx)

	var bulkOps []mongo.WriteModel
	count := 0

	for cursor.Next(ctx) {
		var user bson.M
		if err := cursor.Decode(&user); err != nil {
			continue
		}

		role, ok := user["position"].(string)
		if !ok {
			continue
		}

		newRole := getRoleName(role)
		if newRole == "unknown" {
			continue
		}

		update := mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": user["_id"]}).
			SetUpdate(bson.M{"$set": bson.M{"position": newRole}})

		bulkOps = append(bulkOps, update)
		count++
	}

	if len(bulkOps) > 0 {
		_, err = userColl.BulkWrite(ctx, bulkOps)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.ChangeCustomerPasswordResDto{
				Status:  false,
				Message: "Failed to update user roles",
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.ChangeCustomerPasswordResDto{
		Status:  true,
		Message: "Successfully updated roles for users",
	})
}

func getRoleName(role string) string {
	switch role {
	case "Dealer/Owner":
		return "dealer"
	case "District Manager":
		return "districtManager"
	case "Retail Store Manager":
		return "storeManager"
	case "Retail Store Assistant Manager":
		return "storeAssistantManager"
	case "Retail Store Associate":
		return "storeAssociate"
	case "Operation":
		return "operation"
	default:
		return "unknown"
	}
}
