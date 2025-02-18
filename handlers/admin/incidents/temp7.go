package incidentsHandlers

import (
	"fmt"
	"strings"
	"tbvAssistant/database"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// UpdateMasterAgentIDsInStores updates the masterAgent.id field in the stores collection
func UpdateMasterAgentIDsInStores(c *fiber.Ctx) error {
	userColl := database.GetCollection("users")
	storeColl := database.GetCollection("stores")

	// Step 1: Fetch all distinct masterAgent firstName and lastName values from stores
	var stores []entity.VeryNewStoreEntity

	storeCursor, err := storeColl.Find(ctx, bson.M{"dealer.firstName": bson.M{"$exists": true}, "dealer.lastName": bson.M{"$exists": true}}, options.Find().SetProjection(bson.M{"dealer.firstName": 1, "dealer.lastName": 1}))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch master agent names from stores: " + err.Error(),
		})
	}
	defer storeCursor.Close(ctx)

	if err := storeCursor.All(ctx, &stores); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to decode store data: " + err.Error(),
		})
	}

	if len(stores) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  false,
			"message": "No masterAgent names found in stores",
		})
	}

	// Step 2: Fetch corresponding user IDs from users collection using both firstName and lastName
	var userMap = make(map[string]primitive.ObjectID) // Map of firstName_lastName -> ID

	var conditions []bson.M
	for _, agent := range stores {
		conditions = append(conditions, bson.M{"dealer.firstName": agent.Dealer.FirstName, "dealer.lastName": agent.Dealer.LastName})
	}

	userCursor, err := userColl.Find(ctx, bson.M{"$or": conditions, "role": "dealer"})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch master agent IDs: " + err.Error(),
		})
	}
	defer userCursor.Close(ctx)

	for userCursor.Next(ctx) {
		var user entity.VeryUserEntity
		if err := userCursor.Decode(&user); err == nil {
			userMap[user.Dealer.FirstName+"_"+user.Dealer.LastName] = user.Id
		}
	}

	fmt.Println(userMap)

	if len(userMap) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  false,
			"message": "No matching master agents found in users collection",
		})
	}

	// Step 3: Update stores collection in bulk using both firstName and lastName
	var totalUpdated int64 = 0
	for key, userID := range userMap {
		names := strings.Split(key, "_")
		filter := bson.M{"dealer.firstName": names[0], "dealer.lastName": names[1]}
		update := bson.M{"$set": bson.M{"dealer.id": userID}}

		res, err := storeColl.UpdateMany(ctx, filter, update)
		if err != nil {
			fmt.Println("Error updating stores for masterAgent:", key, "Error:", err)
		} else {
			totalUpdated += res.ModifiedCount
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":       true,
		"message":      "MasterAgent IDs updated successfully in stores collection",
		"totalUpdated": totalUpdated,
	})
}

// package incidentsHandlers

// import (
// 	"context"
// 	"fmt"
// 	"tbvAssistant/database"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// )

// UpdateDealerIDForFirstName updates the dealer.id field for a specific dealer.firstName
// func UpdateDealerIDForFirstName(c *fiber.Ctx) error {
// 	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
// 	defer cancel()

// 	userColl := database.GetCollection("users")
// 	storeColl := database.GetCollection("stores")

// 	dealerFirstName := "New"
// 	// dealerLastName := "World Logistics"
// 	var dealer struct {
// 		Id primitive.ObjectID `bson:"_id"`
// 	}

// 	// err := userColl.FindOne(ctx, bson.M{"masterAgent.firstName": dealerFirstName, "masterAgent.lastName": dealerLastName, "role": "masterAgent"}).Decode(&dealer)
// 	err := userColl.FindOne(ctx, bson.M{"masterAgent.firstName": dealerFirstName, "role": "masterAgent"}).Decode(&dealer)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
// 				"status":  false,
// 				"message": "No dealer found with firstName: " + dealerFirstName,
// 			})
// 		}
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Error fetching dealer: " + err.Error(),
// 		})
// 	}

// 	// Stores collection me `dealer.firstName: "Abhimanyu"` wale sabhi documents ko update karna
// 	filter := bson.M{"masterAgent.firstName": dealerFirstName}
// 	update := bson.M{"$set": bson.M{"masterAgent.id": dealer.Id}}

// 	res, err := storeColl.UpdateMany(ctx, filter, update)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Failed to update stores: " + err.Error(),
// 		})
// 	}

// 	fmt.Println("Matched:", res.MatchedCount, "Modified:", res.ModifiedCount)

// 	return c.Status(fiber.StatusOK).JSON(fiber.Map{
// 		"status":  true,
// 		"message": "Dealer ID updated successfully in stores collection",
// 	})
// }
