package auth

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	jtoken "github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Verify OTP for signup
// @Description Verify the entered 6 digit OTP
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.SignupVerifyOtpReqDto true "Verify 6 digit OTP and insert data into database"
// @Produce json
// @Success 200 {object} customerAuth.SignupVerifyOtpResDto
// @Router /customer/verify-otp-for-signup-outer [post]
func VerifyOtpForSignupMasterAgentRep(c *fiber.Ctx) error {

	var (
		otpColl = database.GetCollection("otp")
		data    customerAuth.SignupVerifyOtpOuterReqDto
		otpData entity.OtpEntity
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if data.EnteredOTP == "" {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "OTP is required",
		})
	}

	otpFilter := bson.M{"email": primitive.Regex{Pattern: data.Email, Options: "i"}}
	err = otpColl.FindOne(ctx, otpFilter, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: "Invalid OTP",
			})
		}

		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	if data.EnteredOTP != otpData.Otp {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	filter := bson.M{
		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
		"status.registration.registrationRequestStatus": "accepted",
	}

	exists, err := database.GetCollection("user").CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "failed to count docs",
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "email is already in use",
		})
	}

	emailDomain, isValid := validateDomain(data.Email)
	if !isValid {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Invalid domain. Supported TLDs are: .com, .net, .org, .in, .eu, .co, .io, .uk, .us, .ca, .de, .au, .gov, .edu.",
		})
	}

	userFilter := bson.M{
		"masterAgent.domain": emailDomain,
		"status.isDeleted":   false,
		"status.isBlocked":   false,
		"status.registration.registrationRequestStatus": "accepted",
	}

	fmt.Println(emailDomain)

	var masterAgentData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, userFilter).Decode(&masterAgentData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: "No master agent found matching the provided domain: " + data.Domain,
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Error finding masterAgent" + err.Error(),
		})
	}

	if masterAgentData.MasterAgent == nil || len(masterAgentData.MasterAgent.Stores) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "The provided domain does not match any master agent.",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	masterAgentStores := []primitive.ObjectID{}
	if masterAgentData.MasterAgent != nil {
		masterAgentStores = masterAgentData.MasterAgent.Stores
	}

	customerEntity := entity.VeryUserEntity{}
	userId := primitive.NewObjectID()
	registrationRequestStatus := ""
	if masterAgentData.MasterAgent != nil && masterAgentData.MasterAgent.IsApprovalReqIsMasterAgentAutoApprovaluest {
		registrationRequestStatus = "accepted"
		customerEntity = entity.VeryUserEntity{
			Id: userId,
			Login: entity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Role:          "masterAgentRepresentative",
			RoleShortName: "MAR",
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					IsRegistered:              true,
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			MasterAgentRepresentative: &entity.MasterAgentRepresentativeRoleEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				Email:     data.Email,
				MobileNumber: entity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				Position:      data.Position,
				Stores:        masterAgentStores,
				Domain:        data.Domain,
				MasterAgentId: (*primitive.ObjectID)(&masterAgentData.Id),
			},
			Permissions: mapPermissionsOuter(masterAgentData.Permissions),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
	} else {
		registrationRequestStatus = "pending"
		customerEntity = entity.VeryUserEntity{
			Id: userId,
			Login: entity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Role:          "masterAgentRepresentative",
			RoleShortName: "MAR",
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					IsRegistered:              false,
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			MasterAgentRepresentative: &entity.MasterAgentRepresentativeRoleEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				Email:     data.Email,
				MobileNumber: entity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				Position:      data.Position,
				Stores:        masterAgentStores,
				Domain:        data.Domain,
				MasterAgentId: (*primitive.ObjectID)(&masterAgentData.Id),
			},
			Permissions: mapPermissionsOuter(masterAgentData.Permissions),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)
	callback := func(sessCtx mongo.SessionContext) (any, error) {

		_, err := database.GetCollection("user").InsertOne(sessCtx, customerEntity)
		if err != nil {
			return nil, errors.New("failed to insert user data")
		}

		if masterAgentData.MasterAgent != nil && !masterAgentData.MasterAgent.IsApprovalReqIsMasterAgentAutoApprovaluest {

			displayedOnly := []string{"masterAgent"}

			inboxEntity := entity.InboxEntity{
				Id:            primitive.NewObjectID(),
				FirstName:     data.FirstName,
				LastName:      data.LastName,
				UserId:        userId,
				Status:        "pending",
				Stores:        &masterAgentStores,
				MasterAgentId: (*primitive.ObjectID)(&masterAgentData.Id),
				Role:          data.Role,
				DisplayedOnly: displayedOnly,
				CreatedAt:     time.Now().UTC(),
				UpdatedAt:     time.Now().UTC(),
			}

			_, err = database.GetCollection("inbox").InsertOne(sessCtx, inboxEntity)
			if err != nil {
				return nil, errors.New("failed to insert inbox data")
			}
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	_secret := os.Getenv("JWT_SECRET_KEY")

	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"email": data.Email,
		"role":  data.Role,
		"sub":   userId,
		"aud":   os.Getenv("MONGODB_APP_SERVICE_ID"),
		"exp":   time.Now().Add(month * 6).Unix(),
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Token is not valid" + err.Error(),
		})
	}

	return c.Status(200).JSON(customerAuth.SignupVerifyOtpResDto{
		Status:  true,
		Message: "OTP verified successfully and user data inserted",
		Token:   _token,
		Customer: customerAuth.CustomerResDto{
			Id:        userId,
			FirstName: data.FirstName,
			LastName:  data.LastName,
			Email:     data.Email,
			Image:     "",
			Status:    &registrationRequestStatus,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: data.MobileNumber.DialCode,
				Number:   data.MobileNumber.Number,
			},
			PinNumber:     data.PinNumber,
			Landline:      data.LandLine,
			Role:          data.Role,
			StoreAddress:  convertAddAddressRes((*customerAuth.StoreAddress)(data.BusinessAddress)),
			RoleShortName: "MAR",
			Permissions:   mapPermissionsOuterRes(masterAgentData.Permissions),
		},
	})
}

var allowedTLDs = map[string]bool{
	".com": true, ".net": true, ".org": true, ".in": true, ".eu": true,
	".co": true, ".io": true, ".uk": true, ".us": true, ".ca": true,
	".de": true, ".au": true, ".gov": true, ".edu": true,
}

func validateDomain(email string) (string, bool) {
	emailParts := strings.Split(email, "@")
	if len(emailParts) != 2 {
		return "", false
	}

	emailDomain := emailParts[1]
	domainParts := strings.Split(emailDomain, ".")
	if len(domainParts) < 2 {
		return "", false
	}

	tld := "." + domainParts[len(domainParts)-1]

	if _, exists := allowedTLDs[tld]; !exists {
		return "", false
	}

	return emailDomain, true
}

func mapPermissionsOuter(entityPermissions *[]entity.PermissionsData) *[]entity.PermissionsData {
	if entityPermissions == nil {
		return nil
	}

	result := make([]entity.PermissionsData, len(*entityPermissions))
	for i, permission := range *entityPermissions {
		mappedPermissions := make([]entity.PermissionsEntityPart, len(permission.Permissions))
		for j, permEntity := range permission.Permissions {
			var subPermissions []entity.SubPermissions
			if permEntity.SubPermissions != nil {
				subPermissions = make([]entity.SubPermissions, len(*permEntity.SubPermissions))
				for k, subPerm := range *permEntity.SubPermissions {
					subPermissions[k] = entity.SubPermissions{
						Title: subPerm.Title,
						Tag:   subPerm.Tag,
					}
				}
			}

			mappedPermissions[j] = entity.PermissionsEntityPart{
				Title:          permEntity.Title,
				Tag:            permEntity.Tag,
				SubPermissions: &subPermissions,
			}
		}

		result[i] = entity.PermissionsData{
			ToolName:    permission.ToolName,
			Tool:        permission.Tool,
			Permissions: mappedPermissions,
		}
	}
	return &result
}

func mapPermissionsOuterRes(entityPermissions *[]entity.PermissionsData) *[]customerAuth.Permissions {
	if entityPermissions == nil {
		return nil
	}

	result := make([]customerAuth.Permissions, len(*entityPermissions))
	for i, permission := range *entityPermissions {
		mappedPermissions := make([]customerAuth.PermissionsEntityPart, len(permission.Permissions))
		for j, permEntity := range permission.Permissions {
			var subPermissions []customerAuth.SubPermissions
			if permEntity.SubPermissions != nil {
				subPermissions = make([]customerAuth.SubPermissions, len(*permEntity.SubPermissions))
				for k, subPerm := range *permEntity.SubPermissions {
					subPermissions[k] = customerAuth.SubPermissions{
						Title: subPerm.Title,
						Tag:   subPerm.Tag,
					}
				}
			}

			mappedPermissions[j] = customerAuth.PermissionsEntityPart{
				Title:          permEntity.Title,
				Tag:            permEntity.Tag,
				SubPermissions: &subPermissions,
			}
		}

		result[i] = customerAuth.Permissions{
			ToolName:    permission.ToolName,
			Tool:        permission.Tool,
			Permissions: mappedPermissions,
		}
	}
	return &result
}
