package dealer

import (
	"context"
	"time"

	"tbvAssistant/database"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func ValidateEmailLink(c *fiber.Ctx) error {
	ctx := context.TODO()
	tokenId := c.Query("tokenId")
	if tokenId == "" {
		return c.Status(400).JSON(fiber.Map{"status": false, "message": "Invalid or missing token."})
	}

	var link entity.ExpiredlinksEntity
	err := database.GetCollection("expiredLink").FindOne(ctx, bson.M{"tokenId": tokenId}).Decode(&link)

	if err == nil {
		_, updateErr := database.GetCollection("expiredLink").UpdateOne(
			ctx,
			bson.M{"tokenId": tokenId},
			bson.M{"$set": bson.M{"updatedAt": time.Now().UTC()}},
		)
		if updateErr != nil {
			return c.Status(500).JSON(fiber.Map{"status": false, "message": "Failed to update link."})
		}
		return c.Status(200).JSON(fiber.Map{"status": true, "message": "Link updated successfully."})
	}

	newLink := entity.ExpiredlinksEntity{
		Id:        primitive.NewObjectID(),
		TokenId:   tokenId,
		IsUsed:    false,
		ExpiredAt: time.Now().UTC().Add(7 * 24 * time.Hour),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, insertErr := database.GetCollection("expiredLink").InsertOne(ctx, newLink)
	if insertErr != nil {
		return c.Status(500).JSON(fiber.Map{"status": false, "message": "Failed to insert new link."})
	}

	return c.Status(200).JSON(fiber.Map{"status": true, "message": "New link created successfully.", "data": newLink})
}
