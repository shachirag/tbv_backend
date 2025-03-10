package auth

import (
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Verify OTP for signup
// @Description Verify the entered 6 digit OTP
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.ChangeApprovalRequestReqDto true "Verify 6 digit OTP and insert data into database"
// @Produce json
// @Success 200 {object} customerAuth.ChangeApprovalRequestResDto
// @Router /customerAdmin/common/auto-approval-request [post]
func ChangeIsApprovalRequest(c *fiber.Ctx) error {

	var data customerAuth.ChangeApprovalRequestReqDto

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.ChangeApprovalRequestResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	update := bson.M{
		"$set": bson.M{
			"masterAgent.isApprovalRequest": data.IsMasterAgentAutoApproval,
			"updatedAt":                     time.Now().UTC(),
		},
	}

	_, err = database.GetCollection("user").UpdateOne(ctx, bson.M{"_id": data.MasterAgentId}, update)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.ChangeApprovalRequestResDto{
			Status:  false,
			Message: "failed to change is approval request",
		})
	}

	return c.Status(200).JSON(customerAuth.ChangeApprovalRequestResDto{
		Status:  true,
		Message: "Changed successfully",
	})
}
