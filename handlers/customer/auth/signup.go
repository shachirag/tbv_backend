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

// @Summary Signup customer
// @Description SignupCustomer
// @Tags customer authorization
// @Param signup body customerAuth.CustomerReqDto true "send 6 digit otp to email for signup"
// @Produce json
// @Success 200 {object} customerAuth.CustomerResponseDto
// @Router /customer/signup [post]
func SignupCustomer(c *fiber.Ctx) error {
	var (
		otpColl  = database.GetCollection("otp")
		userColl = database.GetCollection("user")
		data     customerAuth.CustomerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)
	isNewCustomer := true

	emailFilter := bson.M{
		"login.email":      primitive.Regex{Pattern: smallEmail, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
	}

	var existingUser entity.VeryUserEntity

	err = userColl.FindOne(ctx, emailFilter).Decode(&existingUser)
	if err == nil {
		if existingUser.Status.Registration.RegistrationRequestStatus != nil && *existingUser.Status.Registration.RegistrationRequestStatus == "accepted" {
			return c.Status(400).JSON(customerAuth.CustomerResponseDto{
				Status:        false,
				Message:       "Email is already in use",
				IsNewCustomer: false,
			})
		} else if existingUser.Status.Registration.RegistrationRequestStatus == nil {
			isNewCustomer = false
		} else if existingUser.Status.Registration.RegistrationRequestStatus != nil && *existingUser.Status.Registration.RegistrationRequestStatus == "pending" {
			isNewCustomer = false
		}
	} else if err != mongo.ErrNoDocuments {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Database error: " + err.Error(),
		})
	}

	// otp := "111111"
	otp := utils.Generate6DigitOtp()

	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     smallEmail,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Failed to store OTP in the database: " + err.Error(),
		})
	}

	err = utils.SendSignupEmail(smallEmail, "User", otp)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.CustomerResponseDto{
		Status:        true,
		Message:       "OTP sent successfully",
		IsNewCustomer: isNewCustomer,
	})
}
