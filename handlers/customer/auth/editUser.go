package auth

import (
	"errors"
	"fmt"
	"tbvAssistant/database"
	customerAuth "tbvAssistant/dto/customer/auth"
	middleware "tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Update customer
// @Description Update customer
// @Tags customer authorization
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param customer formData customerAuth.UpdateCustomerReqDto true "Update data of customer"
// @Param newCustomerImage formData file false "customer profile image"
// @Produce json
// @Success 200 {object} customerAuth.UpdateCustomerResDto
// @Router /customerAdmin/profile/update-customer [put]
func UpdateCustomer(c *fiber.Ctx) error {
	var (
		userColl = database.GetCollection("user")
		user     entity.VeryUserEntity
		data     customerAuth.UpdateCustomerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	middlewareData := middleware.GetMiddlewareData(c)

	filter := bson.M{"_id": middlewareData.Id}
	result := userColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(customerAuth.UpdateCustomerResDto{
				Status:  false,
				Message: "customer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "internal server error ",
		})
	}

	err = result.Decode(user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Failed to decode customer data: " + err.Error(),
		})
	}

	formFile, err := c.FormFile("newCustomerImage")
	var imageURL string
	if err != nil {
		imageURL = data.OldImageUrl
	} else {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
				Status:  false,
				Message: "Failed to open image file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("customer/%v-profilepic%s", id.Hex(), formFile.Filename)

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}
	}

	update := bson.M{}
	switch middlewareData.Role {
	case "admin":
		update = bson.M{
			"$set": bson.M{
				"admin.firstName":           data.FirstName,
				"admin.lastName":            data.LastName,
				"admin.mobileNumber.number": data.Number,
				"admin.image":               imageURL,
				"updatedAt":                 time.Now().UTC(),
			},
		}
	case "masterAgent":
		update = bson.M{
			"$set": bson.M{
				"masterAgent.firstName":                 data.FirstName,
				"masterAgent.lastName":                  data.LastName,
				"masterAgent.domain":                    data.Domain,
				"masterAgent.mobileNumber.number":       data.Number,
				"masterAgent.landline":                  data.Landline,
				"masterAgent.address.mainOfficeAddress": data.Address.MainOfficeAddress,
				"masterAgent.image":                     imageURL,
				"updatedAt":                             time.Now().UTC(),
			},
		}
	case "masterAgentRepresentative":
		update = bson.M{
			"$set": bson.M{
				"masterAgentRepresentative.firstName":           data.FirstName,
				"masterAgentRepresentative.lastName":            data.LastName,
				"masterAgentRepresentative.domain":              data.Domain,
				"masterAgentRepresentative.mobileNumber.number": data.Number,
				"masterAgentRepresentative.position":            data.Position,
				"masterAgentRepresentative.image":               imageURL,
				"updatedAt":                                     time.Now().UTC(),
			},
		}
	case "dealer":
		update = bson.M{
			"$set": bson.M{
				"dealer.firstName":                 data.FirstName,
				"dealer.lastName":                  data.LastName,
				"dealer.mobileNumber.number":       data.Number,
				"dealer.address.mainOfficeAddress": data.Address.MainOfficeAddress,
				"dealer.address.address":           data.Address.Address,
				"dealer.address.zipCode":           data.Address.ZipCode,
				"dealer.address.state":             data.Address.State,
				"dealer.address.city":              data.Address.City,
				"dealer.pinNumber":                 data.PinNumber,
				"dealer.image":                     imageURL,
				"updatedAt":                        time.Now().UTC(),
			},
		}
	case "districtManager":
		update = bson.M{
			"$set": bson.M{
				"districtManager.firstName":                 data.FirstName,
				"districtManager.lastName":                  data.LastName,
				"districtManager.mobileNumber.number":       data.Number,
				"districtManager.address.mainOfficeAddress": data.Address.MainOfficeAddress,
				"districtManager.address.address":           data.Address.Address,
				"districtManager.address.zipCode":           data.Address.ZipCode,
				"districtManager.address.state":             data.Address.State,
				"districtManager.address.city":              data.Address.City,
				"districtManager.pinNumber":                 data.PinNumber,
				"districtManager.image":                     imageURL,
				"updatedAt":                                 time.Now().UTC(),
			},
		}
	case "storeManager":
		update = bson.M{
			"$set": bson.M{
				"storeManager.firstName":                 data.FirstName,
				"storeManager.lastName":                  data.LastName,
				"storeManager.mobileNumber.number":       data.Number,
				"storeManager.address.mainOfficeAddress": data.Address.MainOfficeAddress,
				"storeManager.address.address":           data.Address.Address,
				"storeManager.address.zipCode":           data.Address.ZipCode,
				"storeManager.address.state":             data.Address.State,
				"storeManager.address.city":              data.Address.City,
				"storeManager.pinNumber":                 data.PinNumber,
				"storeManager.image":                     imageURL,
				"updatedAt":                              time.Now().UTC(),
			},
		}
	case "storeAssistantManager":
		update = bson.M{
			"$set": bson.M{
				"storeAssistantManager.firstName":                 data.FirstName,
				"storeAssistantManager.lastName":                  data.LastName,
				"storeAssistantManager.mobileNumber.number":       data.Number,
				"storeAssistantManager.address.mainOfficeAddress": data.Address.MainOfficeAddress,
				"storeAssistantManager.address.address":           data.Address.Address,
				"storeAssistantManager.address.zipCode":           data.Address.ZipCode,
				"storeAssistantManager.address.state":             data.Address.State,
				"storeAssistantManager.address.city":              data.Address.City,
				"storeAssistantManager.image":                     imageURL,
				"storeAssistantManager.pinNumber":                 data.PinNumber,
				"updatedAt":                                       time.Now().UTC(),
			},
		}
	case "storeAssociate":
		update = bson.M{
			"$set": bson.M{
				"storeAssociate.firstName":                 data.FirstName,
				"storeAssociate.lastName":                  data.LastName,
				"storeAssociate.mobileNumber.number":       data.Number,
				"storeAssociate.address.mainOfficeAddress": data.Address.MainOfficeAddress,
				"storeAssociate.address.address":           data.Address.Address,
				"storeAssociate.address.zipCode":           data.Address.ZipCode,
				"storeAssociate.address.state":             data.Address.State,
				"storeAssociate.address.city":              data.Address.City,
				"storeAssociate.pinNumber":                 data.PinNumber,
				"storeAssociate.image":                     imageURL,
				"updatedAt":                                time.Now().UTC(),
			},
		}
	case "operation":
		update = bson.M{
			"$set": bson.M{
				"operation.firstName":                 data.FirstName,
				"operation.lastName":                  data.LastName,
				"operation.mobileNumber.number":       data.Number,
				"operation.address.mainOfficeAddress": data.Address.MainOfficeAddress,
				"operation.address.address":           data.Address.Address,
				"operation.address.zipCode":           data.Address.ZipCode,
				"operation.address.state":             data.Address.State,
				"operation.address.city":              data.Address.City,
				"operation.pinNumber":                 data.PinNumber,
				"operation.image":                     imageURL,
				"updatedAt":                           time.Now().UTC(),
			},
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Invalid Role",
		})
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		updateRes, err := userColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to update customer")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("customer not found")
		}

		inboxFilter := bson.M{
			"userId": middlewareData.Id,
			"status": "pending",
		}

		inboxUpdate := bson.M{
			"$set": bson.M{
				"firstName": data.FirstName,
				"lastName":  data.LastName,
			},
		}

		_, err = database.GetCollection("inbox").UpdateOne(sessCtx, inboxFilter, inboxUpdate)
		if err != nil {
			return nil, errors.New("failed to update user in inbox")
		}

		if user.Role == "dealer" || user.Role == "masterAgent" {
			storeFilter := bson.M{}
			storeUpdate := bson.M{}
			switch user.Role {
			case "dealer":
				storeFilter = bson.M{
					"dealer.id": middlewareData.Id,
				}
				storeUpdate = bson.M{
					"$set": bson.M{
						"dealer.firstName": data.FirstName,
						"dealer.lastName":  data.LastName,
					},
				}
			case "masterAgent":
				storeFilter = bson.M{
					"masterAgent.id": middlewareData.Id,
				}
				storeUpdate = bson.M{
					"$set": bson.M{
						"masterAgent.firstName": data.FirstName,
						"masterAgent.lastName":  data.LastName,
					},
				}
			}
			_, err = database.GetCollection("store").UpdateMany(sessCtx, storeFilter, storeUpdate)
			if err != nil {
				return nil, errors.New("failed to update store")
			}
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.UpdateCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.UpdateCustomerResDto{
		Status:  true,
		Message: "Customer data updated successfully",
	})
}
