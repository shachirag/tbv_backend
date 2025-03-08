package dealer

import (
	"time"

	"tbvAssistant/database"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func ValidateEmailLink(c *fiber.Ctx) error {
	tokenId := c.Query("tokenId")
	if tokenId == "" {
		return c.Status(400).JSON(fiber.Map{"status": false, "message": "Invalid or missing token."})
	}

	var link entity.ExpiredlinksEntity
	err := database.GetCollection("expiredLinks").FindOne(ctx, bson.M{"tokenId": tokenId}).Decode(&link)
	if err != nil {
		newLink := entity.ExpiredlinksEntity{
			Id:        primitive.NewObjectID(),
			TokenId:   tokenId,
			IsUsed:    false,
			ExpiredAt: time.Now().Add(24 * time.Hour),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}

		_, insertErr := database.GetCollection("expiredLink").InsertOne(ctx, newLink)
		if insertErr != nil {
			return c.Status(500).JSON(fiber.Map{"status": false, "message": "Failed to insert new link."})
		}
		return c.Status(200).JSON(fiber.Map{"status": true, "message": "New link created.", "data": newLink})
	}

	if time.Now().After(link.ExpiredAt) {
		return c.Status(400).JSON(fiber.Map{"status": false, "message": "Link has expired."})
	}

	if link.IsUsed {
		return c.Status(400).JSON(fiber.Map{"status": false, "message": "This link has already been used."})
	}

	_, err = database.GetCollection("expiredLink").UpdateOne(
		ctx,
		bson.M{"tokenId": tokenId},
		bson.M{"$set": bson.M{"isUsed": true, "updatedAt": time.Now().UTC()}},
		options.Update().SetUpsert(false),
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": false, "message": "Failed to update link status."})
	}

	return c.Status(200).JSON(fiber.Map{"status": true, "message": "Link validated successfully."})
}
