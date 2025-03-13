// package auth

// import (
// 	"errors"
// 	"fmt"
// 	"os"
// 	"strings"
// 	"tbvAssistant/database"
// 	customerAuth "tbvAssistant/dto/customer/auth"
// 	"tbvAssistant/entity"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	jtoken "github.com/golang-jwt/jwt/v4"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// 	"go.mongodb.org/mongo-driver/mongo/options"
// 	"golang.org/x/crypto/bcrypt"
// )

// // @Summary Verify OTP for signup
// // @Description Verify the entered 6 digit OTP
// // @Tags customer authorization
// // @Accept application/json
// // @Param customer body customerAuth.SignupVerifyOtpReqDto true "Verify 6 digit OTP and insert data into database"
// // @Produce json
// // @Success 200 {object} customerAuth.SignupVerifyOtpResDto
// // @Router /customer/verify-otp-for-signup-outer [post]
// func VerifyOtpForSignupMasterAgentRep(c *fiber.Ctx) error {

// 	var (
// 		otpColl = database.GetCollection("otp")
// 		data    customerAuth.SignupVerifyOtpOuterReqDto
// 		otpData entity.OtpEntity
// 	)

// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	if data.EnteredOTP == "" {
// 		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "OTP is required",
// 		})
// 	}

// 	otpFilter := bson.M{"email": primitive.Regex{Pattern: data.Email, Options: "i"}}
// 	err = otpColl.FindOne(ctx, otpFilter, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
// 				Status:  false,
// 				Message: "Invalid OTP",
// 			})
// 		}

// 		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Internal server error, while getting the user: " + err.Error(),
// 		})
// 	}

// 	if data.EnteredOTP != otpData.Otp {
// 		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Invalid OTP",
// 		})
// 	}

// 	filter := bson.M{
// 		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
// 		"status.isDeleted": false,
// 		"status.isBlocked": false,
// 		"status.registration.registrationRequestStatus": "accepted",
// 	}

// 	exists, err := database.GetCollection("user").CountDocuments(ctx, filter)
// 	if err != nil {
// 		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "failed to count docs",
// 		})
// 	}

// 	if exists > 0 {
// 		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "email is already in use",
// 		})
// 	}

// 	emailDomain, isValid := validateDomain(data.Email)
// 	if !isValid {
// 		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"status":  false,
// 			"message": "Invalid domain. Supported TLDs are: .com, .net, .org, .in, .eu, .co, .io, .uk, .us, .ca, .de, .au, .gov, .edu.",
// 		})
// 	}

// 	userFilter := bson.M{
// 		"masterAgent.domain": emailDomain,
// 		"status.isDeleted":   false,
// 		"status.isBlocked":   false,
// 		"status.registration.registrationRequestStatus": "accepted",
// 	}

// 	fmt.Println(emailDomain)

// 	var masterAgentData entity.VeryUserEntity
// 	err = database.GetCollection("user").FindOne(ctx, userFilter).Decode(&masterAgentData)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusNotFound).JSON(customerAuth.SignupVerifyOtpResDto{
// 				Status:  false,
// 				Message: "No master agent found matching the provided domain: " + data.Domain,
// 			})
// 		}

// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Error finding masterAgent" + err.Error(),
// 		})
// 	}

// 	if masterAgentData.MasterAgent == nil || len(masterAgentData.MasterAgent.Stores) == 0 {
// 		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "The provided domain does not match any master agent.",
// 		})
// 	}

// 	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Failed to hash the password: " + err.Error(),
// 		})
// 	}

// 	masterAgentStores := []primitive.ObjectID{}
// 	if masterAgentData.MasterAgent != nil {
// 		masterAgentStores = masterAgentData.MasterAgent.Stores
// 	}

// 	customerEntity := entity.VeryUserEntity{}
// 	userId := primitive.NewObjectID()
// 	registrationRequestStatus := ""
// 	if masterAgentData.MasterAgent != nil && masterAgentData.MasterAgent.IsApprovalReqIsMasterAgentAutoApprovaluest {
// 		registrationRequestStatus = "accepted"
// 		customerEntity = entity.VeryUserEntity{
// 			Id: userId,
// 			Login: entity.Login{
// 				Email:    data.Email,
// 				Password: string(hashedPassword),
// 			},
// 			Role:          "masterAgentRepresentative",
// 			RoleShortName: "MAR",
// 			Status: entity.Status{
// 				IsDeleted: false,
// 				IsBlocked: false,
// 				Registration: entity.Registration{
// 					IsRegistered:              true,
// 					RegistrationRequestStatus: &registrationRequestStatus,
// 				},
// 			},
// 			MasterAgentRepresentative: &entity.MasterAgentRepresentativeRoleEntity{
// 				FirstName: data.FirstName,
// 				LastName:  data.LastName,
// 				Email:     data.Email,
// 				MobileNumber: entity.MobileNumber{
// 					DialCode: data.MobileNumber.DialCode,
// 					Number:   data.MobileNumber.Number,
// 				},
// 				Position:      data.Position,
// 				Stores:        masterAgentStores,
// 				Domain:        data.Domain,
// 				MasterAgentId: (*primitive.ObjectID)(&masterAgentData.Id),
// 			},
// 			Permissions: mapPermissionsOuter(masterAgentData.Permissions),
// 			CreatedAt:   time.Now().UTC(),
// 			UpdatedAt:   time.Now().UTC(),
// 		}
// 	} else {
// 		registrationRequestStatus = "pending"
// 		customerEntity = entity.VeryUserEntity{
// 			Id: userId,
// 			Login: entity.Login{
// 				Email:    data.Email,
// 				Password: string(hashedPassword),
// 			},
// 			Role:          "masterAgentRepresentative",
// 			RoleShortName: "MAR",
// 			Status: entity.Status{
// 				IsDeleted: false,
// 				IsBlocked: false,
// 				Registration: entity.Registration{
// 					IsRegistered:              false,
// 					RegistrationRequestStatus: &registrationRequestStatus,
// 				},
// 			},
// 			MasterAgentRepresentative: &entity.MasterAgentRepresentativeRoleEntity{
// 				FirstName: data.FirstName,
// 				LastName:  data.LastName,
// 				Email:     data.Email,
// 				MobileNumber: entity.MobileNumber{
// 					DialCode: data.MobileNumber.DialCode,
// 					Number:   data.MobileNumber.Number,
// 				},
// 				Position:      data.Position,
// 				Stores:        masterAgentStores,
// 				Domain:        data.Domain,
// 				MasterAgentId: (*primitive.ObjectID)(&masterAgentData.Id),
// 			},
// 			Permissions: mapPermissionsOuter(masterAgentData.Permissions),
// 			CreatedAt:   time.Now().UTC(),
// 			UpdatedAt:   time.Now().UTC(),
// 		}
// 	}

// 	session, err := database.GetMongoClient().StartSession()
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Failed to start session",
// 		})
// 	}
// 	defer session.EndSession(ctx)
// 	callback := func(sessCtx mongo.SessionContext) (any, error) {

// 		_, err := database.GetCollection("user").InsertOne(sessCtx, customerEntity)
// 		if err != nil {
// 			return nil, errors.New("failed to insert user data")
// 		}

// 		if masterAgentData.MasterAgent != nil && !masterAgentData.MasterAgent.IsApprovalReqIsMasterAgentAutoApprovaluest {

// 			displayedOnly := []string{"masterAgent"}

// 			inboxEntity := entity.InboxEntity{
// 				Id:            primitive.NewObjectID(),
// 				FirstName:     data.FirstName,
// 				LastName:      data.LastName,
// 				UserId:        userId,
// 				Status:        "pending",
// 				Stores:        &masterAgentStores,
// 				MasterAgentId: (*primitive.ObjectID)(&masterAgentData.Id),
// 				Role:          data.Role,
// 				DisplayedOnly: displayedOnly,
// 				CreatedAt:     time.Now().UTC(),
// 				UpdatedAt:     time.Now().UTC(),
// 			}

// 			_, err = database.GetCollection("inbox").InsertOne(sessCtx, inboxEntity)
// 			if err != nil {
// 				return nil, errors.New("failed to insert inbox data")
// 			}
// 		}

// 		return nil, nil
// 	}

// 	_, err = session.WithTransaction(ctx, callback)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	_secret := os.Getenv("JWT_SECRET_KEY")

// 	month := (time.Hour * 24) * 30
// 	claims := jtoken.MapClaims{
// 		"email": data.Email,
// 		"role":  data.Role,
// 		"sub":   userId,
// 		"aud":   os.Getenv("MONGODB_APP_SERVICE_ID"),
// 		"exp":   time.Now().Add(month * 6).Unix(),
// 	}

// 	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
// 	_token, err := token.SignedString([]byte(_secret))
// 	if err != nil {
// 		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
// 			Status:  false,
// 			Message: "Token is not valid" + err.Error(),
// 		})
// 	}

// 	return c.Status(200).JSON(customerAuth.SignupVerifyOtpResDto{
// 		Status:  true,
// 		Message: "OTP verified successfully and user data inserted",
// 		Token:   _token,
// 		Customer: customerAuth.CustomerResDto{
// 			Id:        userId,
// 			FirstName: data.FirstName,
// 			LastName:  data.LastName,
// 			Email:     data.Email,
// 			Image:     "",
// 			Status:    &registrationRequestStatus,
// 			MobileNumber: customerAuth.MobileNumber{
// 				DialCode: data.MobileNumber.DialCode,
// 				Number:   data.MobileNumber.Number,
// 			},
// 			PinNumber:     data.PinNumber,
// 			Landline:      data.LandLine,
// 			Role:          data.Role,
// 			// StoreAddress:  convertAddAddressRes((*customerAuth.StoreAddress)(data.BusinessAddress)),
// 			RoleShortName: "MAR",
// 			Permissions:   mapPermissionsOuterRes(masterAgentData.Permissions),
// 		},
// 	})
// }

// var allowedTLDs = map[string]bool{
// 	".com": true, ".net": true, ".org": true, ".in": true, ".eu": true,
// 	".co": true, ".io": true, ".uk": true, ".us": true, ".ca": true,
// 	".de": true, ".au": true, ".gov": true, ".edu": true,
// }

// func validateDomain(email string) (string, bool) {
// 	emailParts := strings.Split(email, "@")
// 	if len(emailParts) != 2 {
// 		return "", false
// 	}

// 	emailDomain := emailParts[1]
// 	domainParts := strings.Split(emailDomain, ".")
// 	if len(domainParts) < 2 {
// 		return "", false
// 	}

// 	tld := "." + domainParts[len(domainParts)-1]

// 	if _, exists := allowedTLDs[tld]; !exists {
// 		return "", false
// 	}

// 	return emailDomain, true
// }

// func mapPermissionsOuter(entityPermissions *[]entity.PermissionsData) *[]entity.PermissionsData {
// 	if entityPermissions == nil {
// 		return nil
// 	}

// 	result := make([]entity.PermissionsData, len(*entityPermissions))
// 	for i, permission := range *entityPermissions {
// 		mappedPermissions := make([]entity.PermissionsEntityPart, len(permission.Permissions))
// 		for j, permEntity := range permission.Permissions {
// 			var subPermissions []entity.SubPermissions
// 			if permEntity.SubPermissions != nil {
// 				subPermissions = make([]entity.SubPermissions, len(*permEntity.SubPermissions))
// 				for k, subPerm := range *permEntity.SubPermissions {
// 					subPermissions[k] = entity.SubPermissions{
// 						Title: subPerm.Title,
// 						Tag:   subPerm.Tag,
// 					}
// 				}
// 			}

// 			mappedPermissions[j] = entity.PermissionsEntityPart{
// 				Title:          permEntity.Title,
// 				Tag:            permEntity.Tag,
// 				SubPermissions: &subPermissions,
// 			}
// 		}

// 		result[i] = entity.PermissionsData{
// 			ToolName:    permission.ToolName,
// 			Tool:        permission.Tool,
// 			Permissions: mappedPermissions,
// 		}
// 	}
// 	return &result
// }

// func mapPermissionsOuterRes(entityPermissions *[]entity.PermissionsData) *[]customerAuth.Permissions {
// 	if entityPermissions == nil {
// 		return nil
// 	}

// 	result := make([]customerAuth.Permissions, len(*entityPermissions))
// 	for i, permission := range *entityPermissions {
// 		mappedPermissions := make([]customerAuth.PermissionsEntityPart, len(permission.Permissions))
// 		for j, permEntity := range permission.Permissions {
// 			var subPermissions []customerAuth.SubPermissions
// 			if permEntity.SubPermissions != nil {
// 				subPermissions = make([]customerAuth.SubPermissions, len(*permEntity.SubPermissions))
// 				for k, subPerm := range *permEntity.SubPermissions {
// 					subPermissions[k] = customerAuth.SubPermissions{
// 						Title: subPerm.Title,
// 						Tag:   subPerm.Tag,
// 					}
// 				}
// 			}

// 			mappedPermissions[j] = customerAuth.PermissionsEntityPart{
// 				Title:          permEntity.Title,
// 				Tag:            permEntity.Tag,
// 				SubPermissions: &subPermissions,
// 			}
// 		}

// 		result[i] = customerAuth.Permissions{
// 			ToolName:    permission.ToolName,
// 			Tool:        permission.Tool,
// 			Permissions: mappedPermissions,
// 		}
// 	}
// 	return &result
// }

package auth

import (
	"errors"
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

	alredySignupFilter := bson.M{
		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
		"status.registration.registrationRequestStatus": "pending",
	}

	alreadySignupExists, err := database.GetCollection("user").CountDocuments(ctx, alredySignupFilter)
	if err != nil {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "failed to count docs",
		})
	}

	if alreadySignupExists > 0 {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Your request is in the inbox of a higher authority. Please wait for approval or rejection.",
		})
	}

	var masterAgentData entity.VeryUserEntity
	if data.Role == "masterAgentRepresentative" {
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
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	var registrationRequestStatus string
	var customerEntity *entity.VeryUserEntity
	masterAgentStores := []primitive.ObjectID{}
	userId := primitive.NewObjectID()
	switch data.Role {
	case "dealer":
		customerEntity, err = createCustomerEntity(userId, data, hashedPassword)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: err.Error(),
			})
		}
	case "masterAgentRepresentative":
		customerEntity = createMasterAgentRepresentativeEntity(userId, data, hashedPassword, masterAgentData)
	case "districtManager":
		customerEntity, err = createCustomerEntity(userId, data, hashedPassword)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: err.Error(),
			})
		}
	case "storeManager":
		customerEntity, err = createCustomerEntity(userId, data, hashedPassword)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: err.Error(),
			})
		}
	case "storeAssistantManager":
		customerEntity, err = createCustomerEntity(userId, data, hashedPassword)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: err.Error(),
			})
		}
	case "storeAssociate":
		customerEntity, err = createCustomerEntity(userId, data, hashedPassword)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: err.Error(),
			})
		}
	case "operation":
		customerEntity, err = createCustomerEntity(userId, data, hashedPassword)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: err.Error(),
			})
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Inavlid Role",
		})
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

		rejectedUserFilter := bson.M{
			"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
			"status.isDeleted": false,
			"status.isBlocked": false,
			"status.registration.registrationRequestStatus": "rejected",
		}

		var existingUser entity.VeryUserEntity
		err := database.GetCollection("user").FindOne(sessCtx, rejectedUserFilter).Decode(&existingUser)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				_, err = database.GetCollection("user").InsertOne(sessCtx, customerEntity)
				if err != nil {
					return nil, errors.New("failed to insert user data: " + err.Error())
				}
			} else {
				return nil, err
			}
		} else {
			updateData := bson.M{}
			switch data.Role {
			case "dealer":
				updateData = bson.M{
					"$set": bson.M{
						"status.registration.registrationRequestStatus": "pending",
						"dealer.firstName":                 data.FirstName,
						"dealer.lastName":                  data.LastName,
						"dealer.mobileNumber.dialCode":     data.MobileNumber.DialCode,
						"dealer.mobileNumber.number":       data.MobileNumber.Number,
						"dealer.address.mainOfficeAddress": data.BusinessAddress.MainOfficeAddress,
						"dealer.address.address":           data.BusinessAddress.Address,
						"dealer.address.zipCode":           data.BusinessAddress.ZipCode,
						"dealer.address.state":             data.BusinessAddress.State,
						"dealer.address.city":              data.BusinessAddress.City,
						"dealer.pinNumber":                 data.PinNumber,
						"updatedAt":                        time.Now(),
					},
				}
			case "masterAgentRepresentative":
				updateData = bson.M{
					"$set": bson.M{
						"status.registration.registrationRequestStatus":       "pending",
						"masterAgentRepresentative.firstName":                 data.FirstName,
						"masterAgentRepresentative.lastName":                  data.LastName,
						"masterAgentRepresentative.mobileNumber.dialCode":     data.MobileNumber.DialCode,
						"masterAgentRepresentative.mobileNumber.number":       data.MobileNumber.Number,
						"masterAgentRepresentative.address.mainOfficeAddress": data.BusinessAddress.MainOfficeAddress,
						"masterAgentRepresentative.address.address":           data.BusinessAddress.Address,
						"masterAgentRepresentative.address.zipCode":           data.BusinessAddress.ZipCode,
						"masterAgentRepresentative.address.state":             data.BusinessAddress.State,
						"masterAgentRepresentative.address.city":              data.BusinessAddress.City,
						"masterAgentRepresentative.pinNumber":                 data.PinNumber,
						"masterAgentRepresentative.domain":                    data.Domain,
						"masterAgentRepresentative.position":                  data.Position,
						"updatedAt":                                           time.Now(),
					},
				}
			case "districtManager":
				updateData = bson.M{
					"$set": bson.M{
						"status.registration.registrationRequestStatus": "pending",
						"districtManager.firstName":                     data.FirstName,
						"districtManager.lastName":                      data.LastName,
						"districtManager.mobileNumber.dialCode":         data.MobileNumber.DialCode,
						"districtManager.mobileNumber.number":           data.MobileNumber.Number,
						"districtManager.address.mainOfficeAddress":     data.BusinessAddress.MainOfficeAddress,
						"districtManager.address.address":               data.BusinessAddress.Address,
						"districtManager.address.zipCode":               data.BusinessAddress.ZipCode,
						"districtManager.address.state":                 data.BusinessAddress.State,
						"districtManager.address.city":                  data.BusinessAddress.City,
						"districtManager.pinNumber":                     data.PinNumber,
						"updatedAt":                                     time.Now(),
					},
				}
			case "storeManager":
				updateData = bson.M{
					"$set": bson.M{
						"status.registration.registrationRequestStatus": "pending",
						"storeManager.firstName":                        data.FirstName,
						"storeManager.lastName":                         data.LastName,
						"storeManager.mobileNumber.dialCode":            data.MobileNumber.DialCode,
						"storeManager.mobileNumber.number":              data.MobileNumber.Number,
						"storeManager.address.mainOfficeAddress":        data.BusinessAddress.MainOfficeAddress,
						"storeManager.address.address":                  data.BusinessAddress.Address,
						"storeManager.address.zipCode":                  data.BusinessAddress.ZipCode,
						"storeManager.address.state":                    data.BusinessAddress.State,
						"storeManager.address.city":                     data.BusinessAddress.City,
						"storeManager.pinNumber":                        data.PinNumber,
						"updatedAt":                                     time.Now(),
					},
				}
			case "storeAssistantManager":
				updateData = bson.M{
					"$set": bson.M{
						"status.registration.registrationRequestStatus":   "pending",
						"storeAssistantManager.firstName":                 data.FirstName,
						"storeAssistantManager.lastName":                  data.LastName,
						"storeAssistantManager.mobileNumber.dialCode":     data.MobileNumber.DialCode,
						"storeAssistantManager.mobileNumber.number":       data.MobileNumber.Number,
						"storeAssistantManager.address.mainOfficeAddress": data.BusinessAddress.MainOfficeAddress,
						"storeAssistantManager.address.address":           data.BusinessAddress.Address,
						"storeAssistantManager.address.zipCode":           data.BusinessAddress.ZipCode,
						"storeAssistantManager.address.state":             data.BusinessAddress.State,
						"storeAssistantManager.address.city":              data.BusinessAddress.City,
						"storeAssistantManager.pinNumber":                 data.PinNumber,
						"updatedAt":                                       time.Now(),
					},
				}
			case "storeAssociate":
				updateData = bson.M{
					"$set": bson.M{
						"status.registration.registrationRequestStatus": "pending",
						"storeAssociate.firstName":                      data.FirstName,
						"storeAssociate.lastName":                       data.LastName,
						"storeAssociate.mobileNumber.dialCode":          data.MobileNumber.DialCode,
						"storeAssociate.mobileNumber.number":            data.MobileNumber.Number,
						"storeAssociate.address.mainOfficeAddress":      data.BusinessAddress.MainOfficeAddress,
						"storeAssociate.address.address":                data.BusinessAddress.Address,
						"storeAssociate.address.zipCode":                data.BusinessAddress.ZipCode,
						"storeAssociate.address.state":                  data.BusinessAddress.State,
						"storeAssociate.address.city":                   data.BusinessAddress.City,
						"storeAssociate.pinNumber":                      data.PinNumber,
						"updatedAt":                                     time.Now(),
					},
				}
			case "operation":
				updateData = bson.M{
					"$set": bson.M{
						"status.registration.registrationRequestStatus": "pending",
						"oepration.firstName":                           data.FirstName,
						"oepration.lastName":                            data.LastName,
						"oepration.mobileNumber.dialCode":               data.MobileNumber.DialCode,
						"oepration.mobileNumber.number":                 data.MobileNumber.Number,
						"oepration.address.mainOfficeAddress":           data.BusinessAddress.MainOfficeAddress,
						"oepration.address.address":                     data.BusinessAddress.Address,
						"oepration.address.zipCode":                     data.BusinessAddress.ZipCode,
						"oepration.address.state":                       data.BusinessAddress.State,
						"oepration.address.city":                        data.BusinessAddress.City,
						"oepration.pinNumber":                           data.PinNumber,
						"updatedAt":                                     time.Now(),
					},
				}
			default:
				return nil, errors.New("invalid role")
			}

			_, err = database.GetCollection("user").UpdateOne(sessCtx, rejectedUserFilter, updateData)
			if err != nil {
				return nil, errors.New("failed to update user data: " + err.Error())
			}

			inboxUpdate := bson.M{
				"$set": bson.M{"status": "pending"},
			}

			_, err = database.GetCollection("inbox").UpdateOne(sessCtx, bson.M{"userId": existingUser.Id}, inboxUpdate)
			if err != nil {
				return nil, errors.New("failed to insert inbox data")
			}
		}

		if data.Role == "masterAgentRepresentative" {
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
		} else {
			displayedOnly := []string{}
			signupUserStores := []primitive.ObjectID{}
			switch data.Role {
			case "dealer":
				displayedOnly = []string{"admin"}
				signupUserStores = customerEntity.Dealer.Stores
			case "districtManager":
				displayedOnly = []string{"admin", "dealer"}
				signupUserStores = customerEntity.DistrictManager.Stores
			case "storeManager":
				displayedOnly = []string{"admin", "dealer", "districtManager"}
				signupUserStores = customerEntity.StoreManager.Stores
			case "storeAssistantManager":
				displayedOnly = []string{"admin", "dealer", "districtManager", "storeManager"}
				signupUserStores = customerEntity.StoreAssistantManager.Stores
			case "storeAssociate":
				displayedOnly = []string{"admin", "dealer", "districtManager", "storeManager", "storeAssistantManager", "operations"}
				signupUserStores = customerEntity.StoreAssociate.Stores
			case "operation":
				displayedOnly = []string{"admin", "dealer", "districtManager", "storeManager", "storeAssistantManager", "storeAssociate"}
				signupUserStores = customerEntity.Operation.Stores
			default:
				return nil, errors.New("invalid role")
			}
			inboxEntity := entity.InboxEntity{
				Id:        primitive.NewObjectID(),
				FirstName: data.FirstName,
				LastName:  data.LastName,
				UserId:    userId,
				Status:    "pending",
				Stores:    &signupUserStores,
				// MasterAgentId: (*primitive.ObjectID)(&masterAgentData.Id),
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
			PinNumber: data.PinNumber,
			Landline:  data.LandLine,
			Role:      data.Role,
			StoreAddress: &customerAuth.StoreAddress{
				MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
				ZipCode:           data.BusinessAddress.ZipCode,
				State:             data.BusinessAddress.State,
				ShortState:        data.BusinessAddress.ShortState,
				City:              data.BusinessAddress.City,
				Address:           data.BusinessAddress.Address,
			},
			RoleShortName: customerEntity.RoleShortName,
			Permissions:   mapPermissionsOuterRes(customerEntity.Permissions),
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

func createMasterAgentRepresentativeEntity(userId primitive.ObjectID, data customerAuth.SignupVerifyOtpOuterReqDto, hashedPassword []byte, masterAgentData entity.VeryUserEntity) *entity.VeryUserEntity {
	var masterAgentStores []primitive.ObjectID
	var registrationRequestStatus string

	if masterAgentData.MasterAgent != nil {
		masterAgentStores = masterAgentData.MasterAgent.Stores
	}

	if masterAgentData.MasterAgent != nil && masterAgentData.MasterAgent.IsApprovalReqIsMasterAgentAutoApprovaluest {
		registrationRequestStatus = "accepted"
	} else {
		registrationRequestStatus = "pending"
	}

	return &entity.VeryUserEntity{
		Id: userId,
		Login: entity.Login{
			Email:    data.Email,
			Password: string(hashedPassword),
		},
		Role:          data.Role,
		RoleShortName: "MAR",
		Status: entity.Status{
			IsDeleted: false,
			IsBlocked: false,
			Registration: entity.Registration{
				IsRegistered:              registrationRequestStatus == "accepted",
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

func createCustomerEntity(userId primitive.ObjectID, data customerAuth.SignupVerifyOtpOuterReqDto, hashedPassword []byte) (*entity.VeryUserEntity, error) {

	var storeData entity.VeryNewStoreEntity
	err := database.GetCollection("store").FindOne(ctx, bson.M{"tspId": data.MainTspId, "isDeleted": false}).Decode(&storeData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("No store found for this Main TSP ID, you cannot sign up")
		}
		return nil, errors.New("internal server error" + err.Error())
	}

	if data.Role == "dealer" {
		userCheckFilter := bson.M{
			"_id":              storeData.Dealer.Id,
			"status.isDeleted": false,
			"status.isBlocked": false,
			"status.registration.registrationRequestStatus": "accepted",
		}

		var userData entity.VeryUserEntity
		err = database.GetCollection("user").FindOne(ctx, userCheckFilter).Decode(&userData)
		if err != nil {
			return nil, errors.New("internal server error" + err.Error())
		}

		if userData.Login.Email == data.Email {
			return nil, errors.New("this store already has an assigned dealer")
		}
	}

	registrationRequestStatus := "pending"
	userEntity := entity.VeryUserEntity{}
	switch data.Role {
	case "dealer":
		permissionsResponse, err := GetPermissionsEntityByRole(data.Role)
		if err != nil {
			return nil, err
		}
		var permissionsData []entity.PermissionsData
		if permissionsResponse.DealerDefaultPermissions != nil {
			for _, perm := range *permissionsResponse.DealerDefaultPermissions {
				permissionsData = append(permissionsData, entity.PermissionsData{
					ToolName:    perm.ToolName,
					Tool:        perm.Tool,
					Permissions: convertPermissionsEntityPart(perm.Permissions),
				})
			}
		}
		userEntity = entity.VeryUserEntity{
			Id: userId,
			Login: entity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Role:          data.Role,
			RoleShortName: "DLR",
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					IsRegistered:              false,
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			Dealer: &entity.DealerRoleEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				Email:     data.Email,
				MobileNumber: entity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				PinNumber: data.PinNumber,
				Stores:    []primitive.ObjectID{storeData.Id},
				Address: entity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
				ContactEmails:  []string{storeData.StoreEmail, data.Email},
				ContactNumbers: []string{data.MobileNumber.DialCode + " " + data.MobileNumber.Number},
			},
			Permissions: &permissionsData,
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
	case "districtManager":

		var dealer entity.VeryUserEntity
		userFilter := bson.M{
			"dealer.stores":    storeData.Id,
			"status.isDeleted": false,
			"status.isBlocked": false,
			"status.registration.registrationRequestStatus": "accepted",
		}

		err := database.GetCollection("user").FindOne(ctx, userFilter).Decode(&dealer)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return nil, errors.New("no dealer found for this store, you cannot sign up")
			}
			return nil, err
		}

		if dealer.Dealer == nil || len(dealer.Dealer.Stores) == 0 {
			return nil, errors.New("no dealer found for this store, you cannot sign up")
		}

		permissionsResponse, err := GetPermissionsEntityByRole(data.Role)
		if err != nil {
			return nil, err
		}
		var permissionsData []entity.PermissionsData
		if permissionsResponse.DealerDefaultPermissions != nil {
			for _, perm := range *permissionsResponse.DealerDefaultPermissions {
				permissionsData = append(permissionsData, entity.PermissionsData{
					ToolName:    perm.ToolName,
					Tool:        perm.Tool,
					Permissions: convertPermissionsEntityPart(perm.Permissions),
				})
			}
		}
		userEntity = entity.VeryUserEntity{
			Id: userId,
			Login: entity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Role:          data.Role,
			RoleShortName: "DM",
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					IsRegistered:              false,
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			DistrictManager: &entity.DistrictManagerRoleEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				Email:     data.Email,
				MobileNumber: entity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				PinNumber: data.PinNumber,
				Stores:    []primitive.ObjectID{storeData.Id},
				Address: entity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
			},
			Permissions: &permissionsData,
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
	case "storeManager":

		var dealer entity.VeryUserEntity
		userFilter := bson.M{
			"dealer.stores":    storeData.Id,
			"status.isDeleted": false,
			"status.isBlocked": false,
			"status.registration.registrationRequestStatus": "accepted",
		}

		err := database.GetCollection("user").FindOne(ctx, userFilter).Decode(&dealer)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return nil, errors.New("no dealer found for this store, you cannot sign up")
			}
			return nil, err
		}

		if dealer.Dealer == nil || len(dealer.Dealer.Stores) == 0 {
			return nil, errors.New("no dealer found for this store, you cannot sign up")
		}

		permissionsResponse, err := GetPermissionsEntityByRole(data.Role)
		if err != nil {
			return nil, err
		}
		var permissionsData []entity.PermissionsData
		if permissionsResponse.DealerDefaultPermissions != nil {
			for _, perm := range *permissionsResponse.DealerDefaultPermissions {
				permissionsData = append(permissionsData, entity.PermissionsData{
					ToolName:    perm.ToolName,
					Tool:        perm.Tool,
					Permissions: convertPermissionsEntityPart(perm.Permissions),
				})
			}
		}
		userEntity = entity.VeryUserEntity{
			Id: userId,
			Login: entity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Role:          data.Role,
			RoleShortName: "RSM",
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					IsRegistered:              false,
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			StoreManager: &entity.StoreManagerRoleEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				Email:     data.Email,
				MobileNumber: entity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				PinNumber: data.PinNumber,
				Stores:    []primitive.ObjectID{storeData.Id},
				Address: entity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
			},
			Permissions: &permissionsData,
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
	case "storeAssistantManager":

		var dealer entity.VeryUserEntity
		userFilter := bson.M{
			"dealer.stores":    storeData.Id,
			"status.isDeleted": false,
			"status.isBlocked": false,
			"status.registration.registrationRequestStatus": "accepted",
		}

		err := database.GetCollection("user").FindOne(ctx, userFilter).Decode(&dealer)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return nil, errors.New("no dealer found for this store, you cannot sign up")
			}
			return nil, err
		}

		if dealer.Dealer == nil || len(dealer.Dealer.Stores) == 0 {
			return nil, errors.New("no dealer found for this store, you cannot sign up")
		}

		permissionsResponse, err := GetPermissionsEntityByRole(data.Role)
		if err != nil {
			return nil, err
		}
		var permissionsData []entity.PermissionsData
		if permissionsResponse.DealerDefaultPermissions != nil {
			for _, perm := range *permissionsResponse.DealerDefaultPermissions {
				permissionsData = append(permissionsData, entity.PermissionsData{
					ToolName:    perm.ToolName,
					Tool:        perm.Tool,
					Permissions: convertPermissionsEntityPart(perm.Permissions),
				})
			}
		}
		userEntity = entity.VeryUserEntity{
			Id: userId,
			Login: entity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Role:          data.Role,
			RoleShortName: "RAM",
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					IsRegistered:              false,
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			StoreAssistantManager: &entity.StoreAssistantManagerRoleEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				Email:     data.Email,
				MobileNumber: entity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				PinNumber: data.PinNumber,
				Stores:    []primitive.ObjectID{storeData.Id},
				Address: entity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
			},
			Permissions: &permissionsData,
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
	case "storeAssociate":

		var dealer entity.VeryUserEntity
		userFilter := bson.M{
			"dealer.stores":    storeData.Id,
			"status.isDeleted": false,
			"status.isBlocked": false,
			"status.registration.registrationRequestStatus": "accepted",
		}

		err := database.GetCollection("user").FindOne(ctx, userFilter).Decode(&dealer)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return nil, errors.New("no dealer found for this store, you cannot sign up")
			}
			return nil, err
		}

		if dealer.Dealer == nil || len(dealer.Dealer.Stores) == 0 {
			return nil, errors.New("no dealer found for this store, you cannot sign up")
		}

		permissionsResponse, err := GetPermissionsEntityByRole(data.Role)
		if err != nil {
			return nil, err
		}
		var permissionsData []entity.PermissionsData
		if permissionsResponse.DealerDefaultPermissions != nil {
			for _, perm := range *permissionsResponse.DealerDefaultPermissions {
				permissionsData = append(permissionsData, entity.PermissionsData{
					ToolName:    perm.ToolName,
					Tool:        perm.Tool,
					Permissions: convertPermissionsEntityPart(perm.Permissions),
				})
			}
		}
		userEntity = entity.VeryUserEntity{
			Id: userId,
			Login: entity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Role:          data.Role,
			RoleShortName: "RSA",
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					IsRegistered:              false,
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			StoreAssociate: &entity.StoreAssociateRoleEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				Email:     data.Email,
				MobileNumber: entity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				PinNumber: data.PinNumber,
				Stores:    []primitive.ObjectID{storeData.Id},
				Address: entity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
			},
			Permissions: &permissionsData,
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
	case "operation":

		var dealer entity.VeryUserEntity
		userFilter := bson.M{
			"dealer.stores":    storeData.Id,
			"status.isDeleted": false,
			"status.isBlocked": false,
			"status.registration.registrationRequestStatus": "accepted",
		}

		err := database.GetCollection("user").FindOne(ctx, userFilter).Decode(&dealer)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return nil, errors.New("no dealer found for this store, you cannot sign up")
			}
			return nil, err
		}

		if dealer.Dealer == nil || len(dealer.Dealer.Stores) == 0 {
			return nil, errors.New("no dealer found for this store, you cannot sign up")
		}

		permissionsResponse, err := GetPermissionsEntityByRole(data.Role)
		if err != nil {
			return nil, err
		}
		var permissionsData []entity.PermissionsData
		if permissionsResponse.DealerDefaultPermissions != nil {
			for _, perm := range *permissionsResponse.DealerDefaultPermissions {
				permissionsData = append(permissionsData, entity.PermissionsData{
					ToolName:    perm.ToolName,
					Tool:        perm.Tool,
					Permissions: convertPermissionsEntityPart(perm.Permissions),
				})
			}
		}

		userEntity = entity.VeryUserEntity{
			Id: userId,
			Login: entity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Role:          data.Role,
			RoleShortName: "OPA",
			Status: entity.Status{
				IsDeleted: false,
				IsBlocked: false,
				Registration: entity.Registration{
					IsRegistered:              false,
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			Operation: &entity.OperationRoleEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				Email:     data.Email,
				MobileNumber: entity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				PinNumber: data.PinNumber,
				Stores:    []primitive.ObjectID{storeData.Id},
				Address: entity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
			},
			Permissions: &permissionsData,
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
	}
	return &userEntity, nil
}

func convertPermissionsEntityPart(allPermissions []entity.PermissionsEntityPart) []entity.PermissionsEntityPart {
	var permissionsDataParts []entity.PermissionsEntityPart
	for _, perm := range allPermissions {
		subPermissions := convertSubPermissionsEntityPart(perm.SubPermissions) // Convert sub-permissions

		permissionsDataParts = append(permissionsDataParts, entity.PermissionsEntityPart{
			Title:          perm.Title,
			Tag:            perm.Tag,
			SubPermissions: subPermissions, // Use pointer to slice
		})
	}
	return permissionsDataParts
}

func convertSubPermissionsEntityPart(allPermissions *[]entity.SubPermissions) *[]entity.SubPermissions {
	if allPermissions == nil {
		return nil // Handle nil case properly
	}

	var permissionsDataParts []entity.SubPermissions
	for _, perm := range *allPermissions {
		permissionsDataParts = append(permissionsDataParts, entity.SubPermissions{
			Title: perm.Title,
			Tag:   perm.Tag,
		})
	}
	return &permissionsDataParts // Return pointer to the slice
}

func GetPermissionsEntityByRole(role string) (entity.PermissionMiscEntity, error) {

	var permissionsData entity.PermissionMiscEntity
	miscColl := database.GetCollection("misc")

	err := miscColl.FindOne(ctx, bson.M{"_id": "permissions"}).Decode(&permissionsData)
	if err != nil {
		return entity.PermissionMiscEntity{}, err
	}

	return permissionsData, nil
}

// Retrieves all permissions directly from entity
func GetAllPermissions(permissionsData entity.PermissionMiscEntity) []entity.AllPermission {
	return permissionsData.Permissions
}

// Retrieves role-specific default permissions directly from entity
func GetDefaultPermissions(role string, permissionsData entity.PermissionMiscEntity) []entity.AllPermission {
	switch role {
	case "dealer":
		return getNonNilPermissions(permissionsData.DealerDefaultPermissions)
	case "masterAgent":
		return getNonNilPermissions(permissionsData.MasterAgentDefaultPermissions)
	case "districtManager":
		return getNonNilPermissions(permissionsData.DistrictManagerDefaultPermissions)
	case "storeManager":
		return getNonNilPermissions(permissionsData.StoreManagerDefaultPermissions)
	case "storeAssistantManager":
		return getNonNilPermissions(permissionsData.StoreAssociateManagerDefaultPermissions)
	case "storeAssociate":
		return getNonNilPermissions(permissionsData.StoreAssociateDefaultPermissions)
	case "operation":
		return getNonNilPermissions(permissionsData.OperationsDefaultPermissions)
	default:
		return []entity.AllPermission{}
	}
}

// Ensures we return a valid slice even if the pointer is nil
func getNonNilPermissions(permissions *[]entity.AllPermission) []entity.AllPermission {
	if permissions == nil {
		return []entity.AllPermission{}
	}
	return *permissions
}

// Retrieves all permission entity parts
func GetPermissionsEntityParts(permissions []entity.AllPermission) []entity.PermissionsEntityPart {
	var parts []entity.PermissionsEntityPart
	for _, perm := range permissions {
		parts = append(parts, perm.Permissions...)
	}
	return parts
}

// Retrieves all sub-permissions
func GetSubPermissions(parts []entity.PermissionsEntityPart) []entity.SubPermissions {
	var subPermissions []entity.SubPermissions
	for _, part := range parts {
		if part.SubPermissions != nil {
			subPermissions = append(subPermissions, *part.SubPermissions...)
		}
	}
	return subPermissions
}
