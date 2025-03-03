package storeHandlers

import (
	"tbvAssistant/database"
	store "tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch dealers
// @Description Fetch dealers
// @Tags admin
// @Accept application/json
// @Param role query string true "role"
// @Produce json
// @Success 200 {object} store.GetDealersRes
// @Router /admin/stores/get-unused-dealers-masterAgents [get]
func FetchUnusedMasterAgentsAndDealers(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")

	role := c.Query("role", "")

	filter := bson.M{
		"role":             role,
		"status.isDeleted": false,
		"status.isBlocked": false,
		"status.registration.registrationRequestStatus": "accepted",
	}

	cursor, err := userColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetDealersRes{
			Status:  false,
			Message: "Failed to fetch dealers: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var users []entity.VeryUserEntity
	if err = cursor.All(ctx, &users); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetDealersRes{
			Status:  false,
			Message: "Failed to decode dealers: " + err.Error(),
		})
	}

	var usersData []store.DealersRes
	for _, user := range users {
		var firstName, lastName string
		switch user.Role {
		case "dealer":
			firstName = user.Dealer.FirstName
			lastName = user.Dealer.LastName
		case "masterAgent":
			firstName = user.MasterAgent.FirstName
			lastName = user.MasterAgent.LastName
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(store.GetDealersRes{
				Status:  false,
				Message: "Invalid Role",
			})
		}

		usersData = append(usersData, store.DealersRes{
			Id:        user.Id,
			FirstName: firstName,
			Email:     user.Login.Email,
			LastName:  lastName,
		})
	}

	if len(usersData) == 0 {
		return c.Status(fiber.StatusOK).JSON(store.GetDealersRes{
			Status:     true,
			Message:    "No Data Found",
			DealersRes: []store.DealersRes{},
		})
	}

	return c.Status(fiber.StatusOK).JSON(store.GetDealersRes{
		Status:     true,
		Message:    "Data fetched successfully",
		DealersRes: usersData,
	})
}
