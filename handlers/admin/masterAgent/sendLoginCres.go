package masterAgent

import (
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/masterAgent"
	"tbvAssistant/entity"
	"tbvAssistant/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// @Summary send login creds
// @Description send login creds
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
// @Param admin body masterAgent.AddMasterAgentRepReqDto true "Update data of Incident"
// @Produce json
// @Success 200 {object} masterAgent.AddMasterAgentRepResDto
// @Router /admin/masterAgents/send-login-creds [post]
func SendLoginCredsToMasterAgent(c *fiber.Ctx) error {
	var (
		userColl = database.GetCollection("user")
		data     masterAgent.SendLoginCreds
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	userFilter := bson.M{
		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
		"status.registration.registrationRequestStatus": "accepted",
	}

	var user entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, userFilter).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	if user.Login.Password != "" {
		return c.Status(400).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "You have already sent a password for this masteragent",
		})
	}

	randomPassword := utils.GenerateRandomPassword(12)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(randomPassword), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	encryptedPassword := string(hashedPassword)

	userUpdate := bson.M{
		"$set": bson.M{
			"login.password": encryptedPassword,
		},
	}

	_, err = userColl.UpdateOne(ctx, userFilter, userUpdate)
	if err != nil {
		return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "Failed to insert agent representative data: " + err.Error(),
		})
	}

	firstName := ""
	lastName := ""
	if user.MasterAgent != nil {
		firstName = user.MasterAgent.FirstName
		lastName = user.MasterAgent.LastName
	} else {
		firstName = "User"
		lastName = ""
	}

	sendErr := utils.SendUserPasswordEmail(data.Email, firstName+" "+lastName, randomPassword)
	if sendErr != nil {
		return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + sendErr.Error(),
		})
	}

	// _, sendErr := utils.SendEmailLoginCreds(data.Email, randomPassword)
	// if sendErr != nil {
	// 	return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
	// 		Status:  false,
	// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
	// 	})
	// }

	return c.Status(200).JSON(masterAgent.AddMasterAgentRepResDto{
		Status:  true,
		Message: "Successfully sent login credentials",
	})

}
