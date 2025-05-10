package auth

import (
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

// @Summary Forgot Password
// @Description Forgot Password
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.CustomerForgotPasswordReqDto true "forgot password for Customer"
// @Produce json
// @Success 200 {object} customerAuth.CustomerResponseDto
// @Router /customerAdmin/forgot-password [post]
func ForgotPassword(c *fiber.Ctx) error {
	var (
		userColl = database.GetCollection("user")
		otpColl  = database.GetCollection("otp")
		data     customerAuth.CustomerForgotPasswordReqDto
		user     entity.VeryUserEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
		"status.registration.registrationRequestStatus": "accepted",
	}

	err = userColl.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(customerAuth.CustomerResponseDto{
				Status:  false,
				Message: "Invalid Email: Email not registered",
			})
		}

		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	if user.Status.IsBlocked {
		return c.Status(400).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "User is blocked. Cannot send forgot password email.",
		})
	}

	otp := utils.Generate6DigitOtp()
	// otp := "111111"

	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     data.Email,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Failed to store OTP in the database: " + err.Error(),
		})
	}

	firstName := ""
	lastName := ""
	if user.MasterAgent != nil {
		firstName = user.MasterAgent.FirstName
		lastName = user.MasterAgent.LastName
	} else if user.MasterAgentRepresentative != nil {
		firstName = user.MasterAgentRepresentative.FirstName
		lastName = user.MasterAgentRepresentative.LastName
	} else if user.Dealer != nil {
		firstName = user.Dealer.FirstName
		lastName = user.Dealer.LastName
	} else if user.DistrictManager != nil {
		firstName = user.DistrictManager.FirstName
		lastName = user.DistrictManager.LastName
	} else if user.StoreManager != nil {
		firstName = user.StoreManager.FirstName
		lastName = user.StoreManager.LastName
	} else if user.StoreAssistantManager != nil {
		firstName = user.StoreAssistantManager.FirstName
		lastName = user.StoreAssistantManager.LastName
	} else if user.StoreAssociate != nil {
		firstName = user.StoreAssociate.FirstName
		lastName = user.StoreAssociate.LastName
	} else if user.Operation != nil {
		firstName = user.Operation.FirstName
		lastName = user.Operation.LastName
	} else if user.Admin != nil {
		firstName = user.Admin.FirstName
		lastName = user.Admin.LastName
	} else {
		firstName = "User"
		lastName = ""
	}

	err = utils.SendResendEmail(data.Email, firstName+" "+lastName, otp)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(200).JSON(customerAuth.CustomerResponseDto{
		Status:  true,
		Message: "Successfully sent 6 digit OTP.",
	})
}
