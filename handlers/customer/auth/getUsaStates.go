package auth

import (
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch USA states
// @Description Fetch USA states
// @Tags common apis
// @Accept application/json
// @Produce json
// @Success 200 {object} customerAuth.UsaStatesRes
// @Router /get-usa-states [get]
func FetchUsaStates(c *fiber.Ctx) error {
	miscColl := database.GetCollection("misc")

	filter := bson.M{"_id": "usaStates"}

	var usaStatesData entity.UsaStatesMiscEntity

	err := miscColl.FindOne(ctx, filter).Decode(&usaStatesData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UsaStatesRes{
			Status:  false,
			Message: "Failed to fetch USA states data: " + err.Error(),
		})
	}

	var statesData []customerAuth.States
	for _, state := range usaStatesData.States {
		statesData = append(statesData, customerAuth.States{
			Name:      state.Name,
			ShortName: state.ShortName,
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.UsaStatesRes{
		Status:  true,
		Message: "Successfully fetched USA states",
		Data:    statesData,
	})
}
