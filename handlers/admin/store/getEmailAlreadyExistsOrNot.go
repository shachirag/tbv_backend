package storeHandlers

import (
	"tbvAssistant/database"
	store "tbvAssistant/dto/admin/store"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch dealers
// @Description Fetch dealers
// @Tags admin
// @Accept application/json
// @Param admin body store.EmailAlreadyExistsReq true "add store"
// @Produce json
// @Success 200 {object} store.GetEmailAlreadyExistsRes
// @Router /admin/stores/get-email-already-exist [post]
func GetAlreadyEmailExistsOrNot(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")

	var data store.EmailAlreadyExistsReq

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(store.AddStoreResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"role":             data.Role,
		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
		// "status.registration.registrationRequestStatus": "accepted",
	}

	var userData entity.VeryUserEntity
	err = userColl.FindOne(ctx, filter).Decode(&userData)
	if err != nil {
		return c.Status(fiber.StatusOK).JSON(store.GetEmailAlreadyExistsRes{
			Status:  true,
			Message: "No data found",
			IsExist: false,
		})
	}

	firstName := ""
	lastName := ""
	switch data.Role {
	case "dealer":
		firstName = userData.Dealer.FirstName
		lastName = userData.Dealer.LastName
	case "masterAgent":
		firstName = userData.MasterAgent.FirstName
		lastName = userData.MasterAgent.LastName
	}

	return c.Status(fiber.StatusOK).JSON(store.GetEmailAlreadyExistsRes{
		Status:  true,
		Message: "Email Already Exists",
		IsExist: true,
		EmailAlreadyExistsRes: store.EmailAlreadyExistsRes{
			Id:        userData.Id,
			FirstName: firstName,
			LastName:  lastName,
			Email:     userData.Login.Email,
		},
	})
}
