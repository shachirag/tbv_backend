package auth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/entity"
	"tbvAssistant/entity/subEntity"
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
// @Router /customer/verify-otp-for-signup [post]
func VerifyOtpForSignup(c *fiber.Ctx) error {

	var (
		otpColl = database.GetCollection("otp")
		data    customerAuth.SignupVerifyOtpReqDto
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

	storeFilter := bson.M{
		"tspId": data.MainTspId,
	}

	var storeData entity.StoreEntity
	err = database.GetCollection("store").FindOne(ctx, storeFilter).Decode(&storeData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: "store not found" + err.Error(),
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Error finding store",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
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

	var userId *primitive.ObjectID
	var roleShortName string
	var permissions *[]customerAuth.Permissions
	var status *string
	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		displayedOnly := []string{}
		switch data.Role {
		case "dealer":
			displayedOnly = []string{"admin"}
			userId, roleShortName, status, permissions, err = processDefaultUser(sessCtx, data, storeData.Id, storeData.Email, hashedPassword)
		case "masterAgent":
			displayedOnly = []string{"admin"}
			userId, roleShortName, status, permissions, err = processDefaultUser(sessCtx, data, storeData.Id, storeData.Email, hashedPassword)
		case "districtManager":
			displayedOnly = []string{"admin", "dealer"}
			userId, roleShortName, status, permissions, err = processDefaultUser(sessCtx, data, storeData.Id, storeData.Email, hashedPassword)
		case "storeManager":
			displayedOnly = []string{"admin", "dealer", "districtManager"}
			userId, roleShortName, status, permissions, err = processDefaultUser(sessCtx, data, storeData.Id, storeData.Email, hashedPassword)
		case "storeAssistantManager":
			displayedOnly = []string{"admin", "dealer", "districtManager", "storeManager"}
			userId, roleShortName, status, permissions, err = processDefaultUser(sessCtx, data, storeData.Id, storeData.Email, hashedPassword)
		case "storeAssociate":
			displayedOnly = []string{"admin", "dealer", "districtManager", "storeManager", "storeAssistantManager", "operations"}
			userId, roleShortName, status, permissions, err = processDefaultUser(sessCtx, data, storeData.Id, storeData.Email, hashedPassword)
		case "operation":
			displayedOnly = []string{"admin", "dealer", "districtManager", "storeManager", "storeAssistantManager", "storeAssociate"}
			userId, roleShortName, status, permissions, err = processDefaultUser(sessCtx, data, storeData.Id, storeData.Email, hashedPassword)
		default:
			return nil, errors.New("invalid role")
		}

		if userId == nil {
			return nil, errors.New("userId becomes nil" + err.Error())
		}

		inboxEntity := entity.InboxEntity{
			Id:            primitive.NewObjectID(),
			FirstName:     data.FirstName,
			LastName:      data.LastName,
			UserId:        *userId,
			Status:        "pending",
			DisplayedOnly: displayedOnly,
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
		}

		_, err := database.GetCollection("inbox").InsertOne(sessCtx, inboxEntity)
		if err != nil {
			return nil, errors.New("failed to insert inbox data")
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
			Id:        *userId,
			FirstName: data.FirstName,
			LastName:  data.LastName,
			Email:     data.Email,
			Image:     "",
			Status:    status,
			MobileNumber: customerAuth.MobileNumber{
				DialCode: data.MobileNumber.DialCode,
				Number:   data.MobileNumber.Number,
			},
			PinNumber:     data.PinNumber,
			Landline:      data.LandLine,
			Role:          data.Role,
			StoreAddress:  convertAddAddressRes((*customerAuth.StoreAddress)(data.BusinessAddress)),
			RoleShortName: roleShortName,
			Permissions:   permissions,
		},
	})
}

func convertAddAddressRes(input *customerAuth.StoreAddress) *customerAuth.StoreAddress {
	if input == nil {
		return nil
	}

	keyEventsEntity := customerAuth.StoreAddress{
		MainOfficeAddress: input.Address,
		Address:           input.Address,
		ZipCode:           input.ZipCode,
		City:              input.City,
		State:             input.State,
	}

	return &keyEventsEntity
}

func processDefaultUser(sessCtx context.Context, data customerAuth.SignupVerifyOtpReqDto, mainTspId primitive.ObjectID, storeEmail string, hashedPassword []byte) (*primitive.ObjectID, string, *string, *[]customerAuth.Permissions, error) {
	userColl := database.GetCollection("user")

	userFilter := bson.M{}
	switch data.Role {
	case "dealer":
		userFilter = bson.M{
			"dealer.contactEmails": storeEmail,
			"status.isDeleted":     false,
			"status.isBlocked":     false,
		}

		counts, err := userColl.CountDocuments(sessCtx, userFilter)
		if err != nil {
			return nil, "", nil, nil, errors.New("failed to count users")
		}

		if counts <= 0 {
			return nil, "", nil, nil, errors.New("your %s is incorrect" + mainTspId.Hex())
		}
	}

	filter := bson.M{
		"login.email":                      storeEmail,
		"status.isDeleted":                 false,
		"status.isBlocked":                 false,
		"status.registration.isRegistered": false,
	}
	result := userColl.FindOne(sessCtx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return nil, "", nil, nil, result.Err()
		}
		return nil, "", nil, nil, result.Err()
	}

	var userData entity.VeryUserEntity
	if err := result.Decode(&userData); err != nil {
		return nil, "", nil, nil, err
	}

	if data.Role != "dealer" && data.Role != "masterAgent" {
		tspIdFound := false
		switch data.Role {
		case "districtManager":
			if userData.DistrictManager != nil {
				for _, storeId := range userData.DistrictManager.Stores {
					if storeId == mainTspId {
						tspIdFound = true
						break
					}
				}
			}
			if !tspIdFound {
				return nil, "", nil, nil, fmt.Errorf("invalid tspId: The provided tspId does not match any of your assigned store IDs. Please check your tspId")
			}
		case "storeManager":
			if userData.StoreManager != nil {
				for _, storeId := range userData.StoreManager.Stores {
					if storeId == mainTspId {
						tspIdFound = true
						break
					}
				}
			}
			if !tspIdFound {
				return nil, "", nil, nil, fmt.Errorf("invalid tspId: The provided tspId does not match any of your assigned store IDs. Please check your tspId")
			}

		case "storeAssistantManager":
			if userData.StoreAssistantManager != nil {
				for _, storeId := range userData.StoreAssistantManager.Stores {
					if storeId == mainTspId {
						tspIdFound = true
						break
					}
				}
			}
			if !tspIdFound {
				return nil, "", nil, nil, fmt.Errorf("invalid tspId: The provided tspId does not match any of your assigned store IDs. Please check your tspId")
			}

		case "storeAssociate":
			if userData.StoreAssociate != nil {
				for _, storeId := range userData.StoreAssociate.Stores {
					if storeId == mainTspId {
						tspIdFound = true
						break
					}
				}
			}
			if !tspIdFound {
				return nil, "", nil, nil, fmt.Errorf("invalid tspId: The provided tspId does not match any of your assigned store IDs. Please check your tspId")
			}
		case "operation":
			if userData.Operation != nil {
				for _, storeId := range userData.Operation.Stores {
					if storeId == mainTspId {
						tspIdFound = true
						break
					}
				}
			}
			if !tspIdFound {
				return nil, "", nil, nil, fmt.Errorf("invalid tspId: The provided tspId does not match any of your assigned store IDs. Please check your tspId")
			}

		}
	}

	var customerEntity subEntity.VeryUserEntitySubEntity
	registrationRequestStatus := "pending"
	switch data.Role {
	case "dealer":
		if !isDealerEmailValid(data.Email, userData.Dealer) {
			return nil, "", nil, nil, errors.New("your email is incorrect")
		}
		customerEntity = subEntity.VeryUserEntitySubEntity{
			Login: subEntity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Status: subEntity.Status{
				Registration: subEntity.Registration{
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			Dealer: &subEntity.DealerRoleSubEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				PinNumber: data.PinNumber,
				Address: subEntity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
				MobileNumber: subEntity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				ContactEmails:  []string{data.MobileNumber.DialCode + " " + data.MobileNumber.Number},
				ContactNumbers: []string{data.Email},
			},
			UpdatedAt: time.Now().UTC(),
		}
	case "masterAgent":
		// if !isMasterAgentEmailValid(data.Email, userData.MasterAgent) {
		// 	return nil, "", nil, errors.New("your email is incorrect")
		// }
		landLine := ""
		if data.LandLine != nil {
			landLine = *data.LandLine
		}
		customerEntity = subEntity.VeryUserEntitySubEntity{
			Login: subEntity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Status: subEntity.Status{
				Registration: subEntity.Registration{
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},

			MasterAgent: &subEntity.MasterAgentRoleSubEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				PinNumber: data.PinNumber,
				Landline:  landLine,
				Address: subEntity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
				MobileNumber: subEntity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				// ContactEmails:  []string{data.MobileNumber.DialCode + " " + data.MobileNumber.Number},
				// ContactNumbers: []string{data.Email},
			},
			UpdatedAt: time.Now().UTC(),
		}
	case "districtManager":
		// if !isDistrictManagerEmailValid(data.Email, userData.DistrictManager) {
		// 	return nil, "", nil, errors.New("your email is incorrect")
		// }
		customerEntity = subEntity.VeryUserEntitySubEntity{
			Login: subEntity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Status: subEntity.Status{
				Registration: subEntity.Registration{
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			DistrictManager: &subEntity.DistrictManagerRoleSubEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				PinNumber: data.PinNumber,
				Address: subEntity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
				MobileNumber: subEntity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				// ContactEmails:  []string{data.MobileNumber.DialCode + " " + data.MobileNumber.Number},
				// ContactNumbers: []string{data.Email},
			},
			UpdatedAt: time.Now().UTC(),
		}
	case "storeManager":
		// if !isStoreManagerEmailValid(data.Email, userData.StoreManager) {
		// 	return nil, "", nil, errors.New("your email is incorrect")
		// }
		customerEntity = subEntity.VeryUserEntitySubEntity{
			Login: subEntity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Status: subEntity.Status{
				Registration: subEntity.Registration{
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			StoreManager: &subEntity.StoreManagerRoleSubEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				PinNumber: data.PinNumber,
				Address: subEntity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
				MobileNumber: subEntity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				// ContactEmails:  []string{data.MobileNumber.DialCode + " " + data.MobileNumber.Number},
				// ContactNumbers: []string{data.Email},
			},
			UpdatedAt: time.Now().UTC(),
		}
	case "storeAssistantManager":
		// if !isStoreAssistantManagerEmailValid(data.Email, userData.StoreAssistantManager) {
		// 	return nil, "", nil, errors.New("your email is incorrect")
		// }
		customerEntity = subEntity.VeryUserEntitySubEntity{
			Login: subEntity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Status: subEntity.Status{
				Registration: subEntity.Registration{
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			StoreAssistantManager: &subEntity.StoreAssistantManagerRoleSubEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				PinNumber: data.PinNumber,
				Address: subEntity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
				MobileNumber: subEntity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				// ContactEmails:  []string{data.MobileNumber.DialCode + " " + data.MobileNumber.Number},
				// ContactNumbers: []string{data.Email},
			},
			UpdatedAt: time.Now().UTC(),
		}
	case "storeAssociate":
		// if !isStoreAssociateEmailValid(data.Email, userData.StoreAssociate) {
		// 	return nil, "", nil, errors.New("your email is incorrect")
		// }
		customerEntity = subEntity.VeryUserEntitySubEntity{
			Login: subEntity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Status: subEntity.Status{
				Registration: subEntity.Registration{
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			StoreAssociate: &subEntity.StoreAssociateRoleSubEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				PinNumber: data.PinNumber,
				Address: subEntity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
				MobileNumber: subEntity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				// ContactEmails:  []string{data.MobileNumber.DialCode + " " + data.MobileNumber.Number},
				// ContactNumbers: []string{data.Email},
			},
			UpdatedAt: time.Now().UTC(),
		}
	case "operation":
		// if !isOperationEmailValid(data.Email, userData.Operation) {
		// 	return nil, "", nil, errors.New("your email is incorrect")
		// }
		customerEntity = subEntity.VeryUserEntitySubEntity{
			Login: subEntity.Login{
				Email:    data.Email,
				Password: string(hashedPassword),
			},
			Status: subEntity.Status{
				Registration: subEntity.Registration{
					RegistrationRequestStatus: &registrationRequestStatus,
				},
			},
			Operation: &subEntity.OperationRoleSubEntity{
				FirstName: data.FirstName,
				LastName:  data.LastName,
				PinNumber: data.PinNumber,
				Address: subEntity.Address{
					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
					Address:           data.BusinessAddress.Address,
					ZipCode:           data.BusinessAddress.ZipCode,
					State:             data.BusinessAddress.State,
					City:              data.BusinessAddress.City,
				},
				MobileNumber: subEntity.MobileNumber{
					DialCode: data.MobileNumber.DialCode,
					Number:   data.MobileNumber.Number,
				},
				ContactEmails:  []string{data.MobileNumber.DialCode + " " + data.MobileNumber.Number},
				ContactNumbers: []string{data.Email},
			},
			UpdatedAt: time.Now().UTC(),
		}
	default:
		return nil, "", nil, nil, errors.New("invalid role")
	}

	userUpdateFilter := bson.M{
		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
		"status.isDeleted": false,
		"status.isBlocked": false,
	}

	_, err := userColl.UpdateOne(sessCtx, userUpdateFilter, bson.M{"$set": customerEntity}, options.Update().SetUpsert(true))
	if err != nil {
		return nil, "", nil, nil, err
	}

	mappedPermissions := mapPermissions(userData.Permissions)

	return &userData.Id, userData.RoleShortName, userData.Status.Registration.RegistrationRequestStatus, mappedPermissions, nil
}

func isDealerEmailValid(email string, dealer *entity.DealerRoleEntity) bool {
	for _, contactEmail := range dealer.ContactEmails {
		if email == contactEmail {
			return true
		}
	}
	return false
}

// func isDistrictManagerEmailValid(email string, districtManager *entity.DistrictManagerRoleEntity) bool {
// 	for _, contactEmail := range districtManager.ContactEmails {
// 		if email == contactEmail {
// 			return true
// 		}
// 	}
// 	return false
// }

// func isStoreManagerEmailValid(email string, storeManager *entity.StoreManagerRoleEntity) bool {
// 	for _, contactEmail := range storeManager.ContactEmails {
// 		if email == contactEmail {
// 			return true
// 		}
// 	}
// 	return false
// }

// func isStoreAssistantManagerEmailValid(email string, storeAssistantManager *entity.StoreAssistantManagerRoleEntity) bool {
// 	for _, contactEmail := range storeAssistantManager.ContactEmails {
// 		if email == contactEmail {
// 			return true
// 		}
// 	}
// 	return false
// }

// func isStoreAssociateEmailValid(email string, storeAssociate *entity.StoreAssociateRoleEntity) bool {
// 	for _, contactEmail := range storeAssociate.ContactEmails {
// 		if email == contactEmail {
// 			return true
// 		}
// 	}
// 	return false
// }

// func isOperationEmailValid(email string, operation *entity.OperationRoleEntity) bool {
// 	for _, contactEmail := range operation.ContactEmails {
// 		if email == contactEmail {
// 			return true
// 		}
// 	}
// 	return false
// }

// func isMasterAgentEmailValid(email string, masterAgent *entity.MasterAgentRoleEntity) bool {
// 	if masterAgent.ContactEmails != nil {
// 		for _, contactEmail := range *masterAgent.ContactEmails {
// 			if email == contactEmail {
// 				return true
// 			}
// 		}
// 	}
// 	return false
// }

// func VerifyOtpForSignup(c *fiber.Ctx) error {

// 	var (
// 		otpColl = database.GetCollection("otp")
// 		data    customerAuth.SignupVerifyOtpReqDto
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

// 	storeFilter := bson.M{
// 		"tspId": data.MainTspId,
// 	}

// 	var storeData entity.StoreEntity
// 	err = database.GetCollection("store").FindOne(ctx, storeFilter).Decode(&storeData)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusNotFound).JSON(customerAuth.SignupVerifyOtpResDto{
// 				Status:  false,
// 				Message: "store not found" + err.Error(),
// 			})
// 		}

// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Error finding store",
// 		})
// 	}

// 	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Failed to hash the password: " + err.Error(),
// 		})
// 	}

// 	session, err := database.GetMongoClient().StartSession()
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
// 			Status:  false,
// 			Message: "Failed to start session",
// 		})
// 	}
// 	defer session.EndSession(ctx)

// 	var userId *primitive.ObjectID
// 	var roleShortName string
// 	var status *string
// 	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
// 		displayedOnly := []string{}
// 		switch data.Role {
// 		case "dealer":
// 			displayedOnly = []string{"admin"}
// 			userId, roleShortName, status, err = processDefaultUser(sessCtx, data, storeData.Id, hashedPassword)
// 		case "masterAgent":
// 			displayedOnly = []string{"admin"}
// 			userId, roleShortName, status, err = processDefaultUser(sessCtx, data, storeData.Id, hashedPassword)
// 		case "districtManager":
// 			displayedOnly = []string{"admin", "dealer"}
// 			userId, roleShortName, status, err = processDefaultUser(sessCtx, data, storeData.Id, hashedPassword)
// 		case "storeManager":
// 			displayedOnly = []string{"admin", "dealer", "districtManager"}
// 			userId, roleShortName, status, err = processDefaultUser(sessCtx, data, storeData.Id, hashedPassword)
// 		case "storeAssistantManager":
// 			displayedOnly = []string{"admin", "dealer", "districtManager", "storeManager"}
// 			userId, roleShortName, status, err = processDefaultUser(sessCtx, data, storeData.Id, hashedPassword)
// 		case "storeAssociate":
// 			displayedOnly = []string{"admin", "dealer", "districtManager", "storeManager", "storeAssistantManager", "operations"}
// 			userId, roleShortName, status, err = processDefaultUser(sessCtx, data, storeData.Id, hashedPassword)
// 		case "operations":
// 			displayedOnly = []string{"admin", "dealer", "districtManager", "storeManager", "storeAssistantManager", "storeAssociate"}
// 			userId, roleShortName, status, err = processDefaultUser(sessCtx, data, storeData.Id, hashedPassword)
// 		default:
// 			return nil, errors.New("invalid role")
// 		}

// 		if userId == nil {
// 			return nil, errors.New("userId becomes nil"+err.Error())
// 		}

// 		inboxEntity := entity.InboxEntity{
// 			Id:            primitive.NewObjectID(),
// 			FirstName:     data.FirstName,
// 			LastName:      data.LastName,
// 			UserId:        *userId,
// 			Status:        "pending",
// 			DisplayedOnly: displayedOnly,
// 			CreatedAt:     time.Now().UTC(),
// 			UpdatedAt:     time.Now().UTC(),
// 		}

// 		_, err := database.GetCollection("inbox").InsertOne(sessCtx, inboxEntity)
// 		if err != nil {
// 			return nil, errors.New("failed to insert inbox data")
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
// 			Id:        *userId,
// 			FirstName: data.FirstName,
// 			LastName:  data.LastName,
// 			Email:     data.Email,
// 			Image:     "",
// 			Status:    status,
// 			MobileNumber: customerAuth.MobileNumber{
// 				DialCode: data.MobileNumber.DialCode,
// 				Number:   data.MobileNumber.Number,
// 			},
// 			PinNumber:     data.PinNumber,
// 			Landline:      data.LandLine,
// 			Role:          data.Role,
// 			StoreAddress:  convertAddAddressRes((*customerAuth.StoreAddress)(data.BusinessAddress)),
// 			RoleShortName: roleShortName,
// 		},
// 	})
// }

// func convertAddAddressRes(input *customerAuth.StoreAddress) *customerAuth.StoreAddress {
// 	if input == nil {
// 		return nil
// 	}

// 	keyEventsEntity := customerAuth.StoreAddress{
// 		MainOfficeAddress: input.Address,
// 		Address:           input.Address,
// 		ZipCode:           input.ZipCode,
// 		City:              input.City,
// 		State:             input.State,
// 	}

// 	return &keyEventsEntity
// }

// func processDefaultUser(sessCtx context.Context, data customerAuth.SignupVerifyOtpReqDto, mainTspId primitive.ObjectID, hashedPassword []byte) (*primitive.ObjectID, string, *string, error) {
// 	userColl := database.GetCollection("user")

// 	userFilter := bson.M{
// 		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
// 		"status.isDeleted": false,
// 		"status.isBlocked": false,
// 	}

// 	result := userColl.FindOne(sessCtx, userFilter)
// 	if result.Err() != nil {
// 		if result.Err() == mongo.ErrNoDocuments {
// 			return nil, "", nil, result.Err()
// 		}
// 		return nil, "", nil, result.Err()
// 	}

// 	var userData entity.VeryUserEntity
// 	if err := result.Decode(&userData); err != nil {
// 		return nil, "", nil, err
// 	}

// 	tspIdFound := false
// 	if userData.Stores != nil {
// 		for _, storeId := range *userData.Stores {
// 			if storeId == mainTspId {
// 				tspIdFound = true
// 				break
// 			}
// 		}
// 	}

// 	if !tspIdFound {
// 		return nil, "", nil, fmt.Errorf("invalid tspId: The provided tspId does not match any of your assigned store IDs. Please check your tspId")
// 	}

// 	var customerEntity subEntity.VeryUserEntitySubEntity
// 	registrationRequestStatus := "pending"
// 	switch data.Role {
// 	case "dealer":
// 		if !isDealerEmailValid(data.Email, userData.Dealer) {
// 			return nil, "", nil, errors.New("your email is incorrect")
// 		}
// 		customerEntity = subEntity.VeryUserEntitySubEntity{
// 			Login: subEntity.Login{
// 				Email:    data.Email,
// 				Password: string(hashedPassword),
// 			},
// 			Status: subEntity.Status{
// 				Registration: subEntity.Registration{
// 					RegistrationRequestStatus: &registrationRequestStatus,
// 				},
// 			},
// 			Dealer: &subEntity.DealerRoleSubEntity{
// 				FirstName: data.FirstName,
// 				LastName:  data.LastName,
// 				PinNumber: data.PinNumber,
// 				Address: subEntity.Address{
// 					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
// 					Address:           data.BusinessAddress.Address,
// 					ZipCode:           data.BusinessAddress.ZipCode,
// 					State:             data.BusinessAddress.State,
// 					City:              data.BusinessAddress.City,
// 				},
// 				MobileNumber: subEntity.MobileNumber{
// 					DialCode: data.MobileNumber.DialCode,
// 					Number:   data.MobileNumber.Number,
// 				},
// 			},
// 			UpdatedAt: time.Now().UTC(),
// 		}
// 	case "masterAgent":
// 		if !isMasterAgentEmailValid(data.Email, userData.MasterAgent) {
// 			return nil, "", nil, errors.New("your email is incorrect")
// 		}
// 		landLine := ""
// 		if data.LandLine != nil {
// 			landLine = *data.LandLine
// 		}
// 		customerEntity = subEntity.VeryUserEntitySubEntity{
// 			Login: subEntity.Login{
// 				Email:    data.Email,
// 				Password: string(hashedPassword),
// 			},
// 			Status: subEntity.Status{
// 				Registration: subEntity.Registration{
// 					RegistrationRequestStatus: &registrationRequestStatus,
// 				},
// 			},

// 			MasterAgent: &subEntity.MasterAgentRoleSubEntity{
// 				FirstName: data.FirstName,
// 				LastName:  data.LastName,
// 				PinNumber: data.PinNumber,
// 				Landline:  landLine,
// 				Address: subEntity.Address{
// 					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
// 					Address:           data.BusinessAddress.Address,
// 					ZipCode:           data.BusinessAddress.ZipCode,
// 					State:             data.BusinessAddress.State,
// 					City:              data.BusinessAddress.City,
// 				},
// 				MobileNumber: subEntity.MobileNumber{
// 					DialCode: data.MobileNumber.DialCode,
// 					Number:   data.MobileNumber.Number,
// 				},
// 			},
// 			UpdatedAt: time.Now().UTC(),
// 		}
// 	case "districtManager":
// 		if !isDistrictManagerEmailValid(data.Email, userData.DistrictManager) {
// 			return nil, "", nil, errors.New("your email is incorrect")
// 		}
// 		customerEntity = subEntity.VeryUserEntitySubEntity{
// 			Login: subEntity.Login{
// 				Email:    data.Email,
// 				Password: string(hashedPassword),
// 			},
// 			Status: subEntity.Status{
// 				Registration: subEntity.Registration{
// 					RegistrationRequestStatus: &registrationRequestStatus,
// 				},
// 			},
// 			DistrictManager: &subEntity.DistrictManagerRoleSubEntity{
// 				FirstName: data.FirstName,
// 				LastName:  data.LastName,
// 				PinNumber: data.PinNumber,
// 				Address: subEntity.Address{
// 					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
// 					Address:           data.BusinessAddress.Address,
// 					ZipCode:           data.BusinessAddress.ZipCode,
// 					State:             data.BusinessAddress.State,
// 					City:              data.BusinessAddress.City,
// 				},
// 				MobileNumber: subEntity.MobileNumber{
// 					DialCode: data.MobileNumber.DialCode,
// 					Number:   data.MobileNumber.Number,
// 				},
// 			},
// 			UpdatedAt: time.Now().UTC(),
// 		}
// 	case "storeManager":
// 		if !isStoreManagerEmailValid(data.Email, userData.StoreManager) {
// 			return nil, "", nil, errors.New("your email is incorrect")
// 		}
// 		customerEntity = subEntity.VeryUserEntitySubEntity{
// 			Login: subEntity.Login{
// 				Email:    data.Email,
// 				Password: string(hashedPassword),
// 			},
// 			Status: subEntity.Status{
// 				Registration: subEntity.Registration{
// 					RegistrationRequestStatus: &registrationRequestStatus,
// 				},
// 			},
// 			StoreManager: &subEntity.StoreManagerRoleSubEntity{
// 				FirstName: data.FirstName,
// 				LastName:  data.LastName,
// 				PinNumber: data.PinNumber,
// 				Address: subEntity.Address{
// 					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
// 					Address:           data.BusinessAddress.Address,
// 					ZipCode:           data.BusinessAddress.ZipCode,
// 					State:             data.BusinessAddress.State,
// 					City:              data.BusinessAddress.City,
// 				},
// 				MobileNumber: subEntity.MobileNumber{
// 					DialCode: data.MobileNumber.DialCode,
// 					Number:   data.MobileNumber.Number,
// 				},
// 			},
// 			UpdatedAt: time.Now().UTC(),
// 		}
// 	case "storeAssistantManager":
// 		if !isStoreAssistantManagerEmailValid(data.Email, userData.StoreAssistantManager) {
// 			return nil, "", nil, errors.New("your email is incorrect")
// 		}
// 		customerEntity = subEntity.VeryUserEntitySubEntity{
// 			Login: subEntity.Login{
// 				Email:    data.Email,
// 				Password: string(hashedPassword),
// 			},
// 			Status: subEntity.Status{
// 				Registration: subEntity.Registration{
// 					RegistrationRequestStatus: &registrationRequestStatus,
// 				},
// 			},
// 			StoreAssistantManager: &subEntity.StoreAssistantManagerRoleSubEntity{
// 				FirstName: data.FirstName,
// 				LastName:  data.LastName,
// 				PinNumber: data.PinNumber,
// 				Address: subEntity.Address{
// 					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
// 					Address:           data.BusinessAddress.Address,
// 					ZipCode:           data.BusinessAddress.ZipCode,
// 					State:             data.BusinessAddress.State,
// 					City:              data.BusinessAddress.City,
// 				},
// 				MobileNumber: subEntity.MobileNumber{
// 					DialCode: data.MobileNumber.DialCode,
// 					Number:   data.MobileNumber.Number,
// 				},
// 			},
// 			UpdatedAt: time.Now().UTC(),
// 		}
// 	case "storeAssociate":
// 		if !isStoreAssociateEmailValid(data.Email, userData.StoreAssociate) {
// 			return nil, "", nil, errors.New("your email is incorrect")
// 		}
// 		customerEntity = subEntity.VeryUserEntitySubEntity{
// 			Login: subEntity.Login{
// 				Email:    data.Email,
// 				Password: string(hashedPassword),
// 			},
// 			Status: subEntity.Status{
// 				Registration: subEntity.Registration{
// 					RegistrationRequestStatus: &registrationRequestStatus,
// 				},
// 			},
// 			StoreAssociate: &subEntity.StoreAssociateRoleSubEntity{
// 				FirstName: data.FirstName,
// 				LastName:  data.LastName,
// 				PinNumber: data.PinNumber,
// 				Address: subEntity.Address{
// 					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
// 					Address:           data.BusinessAddress.Address,
// 					ZipCode:           data.BusinessAddress.ZipCode,
// 					State:             data.BusinessAddress.State,
// 					City:              data.BusinessAddress.City,
// 				},
// 				MobileNumber: subEntity.MobileNumber{
// 					DialCode: data.MobileNumber.DialCode,
// 					Number:   data.MobileNumber.Number,
// 				},
// 			},
// 			UpdatedAt: time.Now().UTC(),
// 		}
// 	case "operation":
// 		if !isOperationEmailValid(data.Email, userData.Operation) {
// 			return nil, "", nil, errors.New("your email is incorrect")
// 		}
// 		customerEntity = subEntity.VeryUserEntitySubEntity{
// 			Login: subEntity.Login{
// 				Email:    data.Email,
// 				Password: string(hashedPassword),
// 			},
// 			Status: subEntity.Status{
// 				Registration: subEntity.Registration{
// 					RegistrationRequestStatus: &registrationRequestStatus,
// 				},
// 			},
// 			Operation: &subEntity.OperationRoleSubEntity{
// 				FirstName: data.FirstName,
// 				LastName:  data.LastName,
// 				PinNumber: data.PinNumber,
// 				Address: subEntity.Address{
// 					MainOfficeAddress: data.BusinessAddress.MainOfficeAddress,
// 					Address:           data.BusinessAddress.Address,
// 					ZipCode:           data.BusinessAddress.ZipCode,
// 					State:             data.BusinessAddress.State,
// 					City:              data.BusinessAddress.City,
// 				},
// 				MobileNumber: subEntity.MobileNumber{
// 					DialCode: data.MobileNumber.DialCode,
// 					Number:   data.MobileNumber.Number,
// 				},
// 			},
// 			UpdatedAt: time.Now().UTC(),
// 		}
// 	default:
// 		return nil, "", nil, errors.New("invalid role")
// 	}

// 	userUpdateFilter := bson.M{
// 		"login.email":      primitive.Regex{Pattern: data.Email, Options: "i"},
// 		"status.isDeleted": false,
// 		"status.isBlocked": false,
// 	}

// 	_, err := userColl.UpdateOne(sessCtx, userUpdateFilter, bson.M{"$set": customerEntity}, options.Update().SetUpsert(true))
// 	if err != nil {
// 		return nil, "", nil, err
// 	}

// 	return &userData.Id, userData.RoleShortName, userData.Status.Registration.RegistrationRequestStatus, nil
// }
