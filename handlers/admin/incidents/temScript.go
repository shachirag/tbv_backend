package incidentsHandlers

import (
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func RemovePermissions(c *fiber.Ctx) error {
	var (
		tempColl = database.GetCollection("users")
	)

	filter := bson.M{
		"role": "masterAgent",
		// "masterAgent.firstName": "ABMNUS",
	}

	objId, _ := primitive.ObjectIDFromHex("67b2ccc4609e5e10ddc26416")

	update := bson.M{
		"$set": bson.M{
			"status.registration.isRegistered":                true,
			"status.registration.registrationRequestStatus":   "accepted",
			"status.registration.registrationAcceptedBy.id":   objId,
			"status.registration.registrationAcceptedBy.role": "admin",
		},
	}

	// update := bson.M{
	// 	"$set": bson.M{
	// 		"masterAgent.domain": "",
	// 	},
	// }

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

// package incidentsHandlers

// import (
// 	"context"
// 	"tbvAssistant/database"
// 	"tbvAssistant/entity"
// 	incident "tbvAssistant/dto/admin/incidents"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// )

// func MoveMasterAgentsToUsers(c *fiber.Ctx) error {
// 	var (
// 		ctx        = context.Background()
// 		masterColl = database.GetCollection("user")  // Pehle yahi se data nikalenge
// 		usersColl  = database.GetCollection("users") // Isme insert karenge
// 	)

// 	// Master Agents ko filter karna
// 	filter := bson.M{"role": "masterAgent"}

// 	// Sabhi masterAgent users ko fetch karna
// 	cursor, err := masterColl.Find(ctx, filter)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
// 			Status:  false,
// 			Message: "Failed to fetch masterAgent users: " + err.Error(),
// 		})
// 	}
// 	defer cursor.Close(ctx)

// 	// Sabhi documents ko slice me store karna
// 	var masterAgents []entity.VeryUserEntity
// 	if err := cursor.All(ctx, &masterAgents); err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
// 			Status:  false,
// 			Message: "Failed to parse masterAgent users: " + err.Error(),
// 		})
// 	}

// 	// Agar koi masterAgent mila hi nahi toh return
// 	if len(masterAgents) == 0 {
// 		return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
// 			Status:  true,
// 			Message: "No masterAgent users found",
// 		})
// 	}

// 	// Naye collection me insert karna
// 	docs := make([]interface{}, len(masterAgents))
// 	for i, v := range masterAgents {
// 		docs[i] = v
// 	}

// 	_, err = usersColl.InsertMany(ctx, docs)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
// 			Status:  false,
// 			Message: "Failed to insert masterAgent users into users collection: " + err.Error(),
// 		})
// 	}

// 	// (Optional) Master Agents ko purane collection se delete karna
// 	_, err = masterColl.DeleteMany(ctx, filter)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
// 			Status:  false,
// 			Message: "Failed to delete masterAgent users from original collection: " + err.Error(),
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
// 		Status:  true,
// 		Message: "MasterAgent users successfully moved to users collection",
// 	})
// }
