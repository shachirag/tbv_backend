// package auth

// import (
// 	"strings"
// 	"tbvAssistant/database"
// 	customerAuth "tbvAssistant/dto/customer/auth"
// 	"tbvAssistant/entity"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// // @Summary Signup customer
// // @Description SignupCustomer
// // @Tags customer authorization
// // @Param signup body customerAuth.CustomerReqDto true "send 6 digit otp to email for signup"
// // @Produce json
// // @Success 200 {object} customerAuth.CustomerResponseDto
// // @Router /customer/signup [post]
// func SignupCustomer(c *fiber.Ctx) error {
// 	var (
// 		otpColl  = database.GetCollection("otp")
// 		userColl = database.GetCollection("user")
// 		data     customerAuth.CustomerReqDto
// 	)

// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	smallEmail := strings.ToLower(data.Email)
// 	isNewCustomer := false

// 	filter := bson.M{}
// 	if data.Role == "masterAgentRepresentative" {
// 		filter = bson.M{
// 			"login.email":      primitive.Regex{Pattern: smallEmail, Options: "i"},
// 			"status.isDeleted": false,
// 			"status.isBlocked": false,
// 			"status.registration.registrationRequestStatus": bson.M{"$ne": "rejected"},
// 		}
// 	} else {
// 		filter = bson.M{
// 			"login.email":      primitive.Regex{Pattern: smallEmail, Options: "i"},
// 			"status.isDeleted": false,
// 			"status.isBlocked": false,
// 			"status.registration.registrationRequestStatus": "accepted",
// 		}
// 	}

// 	exists, err := userColl.CountDocuments(ctx, filter)
// 	if err != nil {
// 		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	if data.Role == "masterAgentRepresentative" {
// 		if exists == 0 {
// 			isNewCustomer = true
// 		}
// 	} else {
// 		if exists > 0 {
// 			return c.Status(400).JSON(customerAuth.CustomerResponseDto{
// 				Status:        false,
// 				Message:       "Email is already in use",
// 				IsNewCustomer: false,
// 			})
// 		}
// 	}

// 	// Generate OTP
// 	otp := "111111" // utils.Generate6DigitOtp()

// 	// Store OTP in the database
// 	otpData := entity.OtpEntity{
// 		Id:        primitive.NewObjectID(),
// 		Otp:       otp,
// 		Email:     smallEmail,
// 		CreatedAt: time.Now().UTC(),
// 	}

// 	_, err = otpColl.InsertOne(ctx, otpData)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.CustomerResponseDto{
// 			Status:  false,
// 			Message: "Failed to store OTP in the database: " + err.Error(),
// 		})
// 	}

// 	// Send OTP email (uncomment when needed)
// 	// err = utils.SendSignupEmail(smallEmail, "User", otp)
// 	// if err != nil {
// 	// 	return c.Status(500).JSON(customerAuth.CustomerResponseDto{
// 	// 		Status:  false,
// 	// 		Message: "Internal server error, while sending email: " + err.Error(),
// 	// 	})
// 	// }

// 	return c.Status(fiber.StatusOK).JSON(customerAuth.CustomerResponseDto{
// 		Status:        true,
// 		Message:       "OTP sent successfully",
// 		IsNewCustomer: isNewCustomer,
// 	})
// }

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
	isNewCustomer := false

	filter := bson.M{
		"login.email":      primitive.Regex{Pattern: smallEmail, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
		"status.registration.registrationRequestStatus": bson.M{"$in": []string{"accepted", "pending"}},
	}

	exists, err := userColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(customerAuth.CustomerResponseDto{
			Status:        false,
			Message:       "Email is already in use",
			IsNewCustomer: false,
		})
	} else {
		isNewCustomer = true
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
