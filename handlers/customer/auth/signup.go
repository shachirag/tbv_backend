package auth

import (
	"strings"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"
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
	isNewCustomer := true // Default to true

	// Check if user exists with the given email
	emailFilter := bson.M{
		"login.email":      primitive.Regex{Pattern: smallEmail, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
	}

	var existingUser entity.VeryUserEntity

	err = userColl.FindOne(ctx, emailFilter).Decode(&existingUser)
	if err == nil {
		// User exists, check the registrationRequestStatus

		if existingUser.Status.Registration.RegistrationRequestStatus != nil && *existingUser.Status.Registration.RegistrationRequestStatus == "accepted" {
			// If status is "accepted", block signup
			return c.Status(400).JSON(customerAuth.CustomerResponseDto{
				Status:        false,
				Message:       "Email is already in use",
				IsNewCustomer: false,
			})
		} else if existingUser.Status.Registration.RegistrationRequestStatus == nil {
			// If registrationRequestStatus is missing, send OTP but mark as existing user
			isNewCustomer = false
		} else if existingUser.Status.Registration.RegistrationRequestStatus != nil && *existingUser.Status.Registration.RegistrationRequestStatus == "pending" {
			isNewCustomer = false
		}
	} else if err != mongo.ErrNoDocuments {
		// Return error only if it's not a "no documents found" error
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Database error: " + err.Error(),
		})
	}

	// Generate OTP
	otp := "111111" // utils.Generate6DigitOtp()

	// Store OTP in the database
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

	return c.Status(fiber.StatusOK).JSON(customerAuth.CustomerResponseDto{
		Status:        true,
		Message:       "OTP sent successfully",
		IsNewCustomer: isNewCustomer,
	})
}
