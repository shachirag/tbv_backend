package auth

import (
	"strings"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Resend OTP
// @Description Resend 6 digit OTP to email
// @Tags customer authorization
// @Accept application/json
// @Param user body customerAuth.ResendOtpReqDto true "Resend 6 digit OTP to email"
// @Produce json
// @Success 200 {object} customerAuth.UserPasswordResDto
// @Router /customerAdmin/resend-otp [post]
func ResendOTP(c *fiber.Ctx) error {
	var (
		otpColl = database.GetCollection("otp")
		data    customerAuth.ResendOtpReqDto
		otpData entity.OtpEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(customerAuth.UserPasswordResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	err = otpColl.FindOne(ctx, bson.M{"email": smallEmail}).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.UserPasswordResDto{
				Status:  false,
				Message: "No OTP found for the provided email. Please request a new OTP.",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UserPasswordResDto{
			Status:  false,
			Message: "Internal server error while fetching OTP data: " + err.Error(),
		})
	}

	newOTP := utils.Generate6DigitOtp()
	// newOTP := "111111"

	otpData.Otp = newOTP
	otpData.CreatedAt = time.Now().UTC()

	update := bson.M{"$set": bson.M{"otp": newOTP, "createdAt": otpData.CreatedAt}}

	_, err = otpColl.UpdateOne(ctx, bson.M{"email": primitive.Regex{Pattern: data.Email, Options: "i"}}, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UserPasswordResDto{
			Status:  false,
			Message: "Failed to update OTP in the database: " + err.Error(),
		})
	}

	err = utils.SendResendEmail(smallEmail, "User", newOTP)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.UserPasswordResDto{
		Status:  true,
		Message: "Successfully resent 6 digit OTP.",
	})
}
