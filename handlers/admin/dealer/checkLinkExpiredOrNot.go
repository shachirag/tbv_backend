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
		if time.Now().UTC().After(link.ExpiredAt) {
			return c.Status(400).JSON(fiber.Map{"status": false, "message": "Link has expired."})
		}
		if link.IsUsed {
			return c.Status(400).JSON(fiber.Map{"status": false, "message": "This link has already been used."})
		}
	}

	newLink := entity.ExpiredlinksEntity{
		Id:        primitive.NewObjectID(),
		TokenId:   tokenId,
		IsUsed:    false,
		ExpiredAt: time.Now().UTC().Add(7 * 24 * time.Hour),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err = database.GetCollection("expiredLinks").InsertOne(ctx, newLink)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": false, "message": "Failed to process link."})
	}

	return c.Status(200).JSON(fiber.Map{"status": true, "message": "Link validated successfully."})
}
