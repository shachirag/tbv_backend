package commonApis

import (
	"errors"
	"tbvAssistant/database"
	commonApis "tbvAssistant/dto/admin/commonApis"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary edit user
// @Description edit district
// @Tags commonApis
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param user body commonApis.EditUserReqDto true "Update user"
// @Produce json
// @Success 200 {object} commonApis.EditUserResDto
// @Router /customerAdmin/common/edit-user [put]
func EditUser(c *fiber.Ctx) error {
	var (
		userColl = database.GetCollection("user")
		data     commonApis.EditUserReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(commonApis.EditUserResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{"_id": data.UserId}
	var userData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, filter).Decode(&userData)
	if err != nil {
		return c.Status(500).JSON(commonApis.EditUserResDto{
			Status:  false,
			Message: "Failed to get user data: " + err.Error(),
		})
	}

	districtId := []primitive.ObjectID{}
	if data.Districts != nil {
		districtId = *data.Districts
	}

	update := bson.M{}
	switch userData.Role {
	case "districtManager":
		update = bson.M{
			"$set": bson.M{
				"districtManager.firstName":                 data.FirstName,
				"districtManager.lastName":                  data.LastName,
				"districtManager.mobileNumber.dialCode":     data.MobileNumber.DialCode,
				"districtManager.mobileNumber.number":       data.MobileNumber.Number,
				"districtManager.pinNumber":                 data.PinNumber,
				"districtManager.address.mainOfficeAddress": data.Address.MainOfficeAddress,
				"districtManager.address.address":           data.Address.Address,
				"districtManager.address.state":             data.Address.State,
				"districtManager.address.city":              data.Address.City,
				"districtManager.address.zipCode":           data.Address.ZipCode,
				"districtManager.stores":                    data.Stores,
				"districtManager.districts":                 districtId,
				"permissions":                               mapEditPermissions(data.Perimssions),
				"updatedAt":                                 time.Now().UTC(),
			},
		}
	case "storeManager":
		update = bson.M{
			"$set": bson.M{
				"storeManager.firstName":                 data.FirstName,
				"storeManager.lastName":                  data.LastName,
				"storeManager.mobileNumber.dialCode":     data.MobileNumber.DialCode,
				"storeManager.mobileNumber.number":       data.MobileNumber.Number,
				"storeManager.pinNumber":                 data.PinNumber,
				"storeManager.address.mainOfficeAddress": data.Address.MainOfficeAddress,
				"storeManager.address.address":           data.Address.Address,
				"storeManager.address.state":             data.Address.State,
				"storeManager.address.city":              data.Address.City,
				"storeManager.address.zipCode":           data.Address.ZipCode,
				"storeManager.stores":                    data.Stores,
				"permissions":                            mapEditPermissions(data.Perimssions),
				"updatedAt":                              time.Now().UTC(),
			},
		}
	case "storeAssistantManager":
		update = bson.M{
			"$set": bson.M{
				"storeAssistantManager.firstName":                 data.FirstName,
				"storeAssistantManager.lastName":                  data.LastName,
				"storeAssistantManager.mobileNumber.dialCode":     data.MobileNumber.DialCode,
				"storeAssistantManager.mobileNumber.number":       data.MobileNumber.Number,
				"storeAssistantManager.pinNumber":                 data.PinNumber,
				"storeAssistantManager.address.mainOfficeAddress": data.Address.MainOfficeAddress,
				"storeAssistantManager.address.address":           data.Address.Address,
				"storeAssistantManager.address.state":             data.Address.State,
				"storeAssistantManager.address.city":              data.Address.City,
				"storeAssistantManager.address.zipCode":           data.Address.ZipCode,
				"storeAssistantManager.stores":                    data.Stores,
				"permissions":                                     mapEditPermissions(data.Perimssions),
				"updatedAt":                                       time.Now().UTC(),
			},
		}
	case "storeAssociate":
		update = bson.M{
			"$set": bson.M{
				"storeAssociate.firstName":                 data.FirstName,
				"storeAssociate.lastName":                  data.LastName,
				"storeAssociate.mobileNumber.dialCode":     data.MobileNumber.DialCode,
				"storeAssociate.mobileNumber.number":       data.MobileNumber.Number,
				"storeAssociate.pinNumber":                 data.PinNumber,
				"storeAssociate.address.mainOfficeAddress": data.Address.MainOfficeAddress,
				"storeAssociate.address.address":           data.Address.Address,
				"storeAssociate.address.state":             data.Address.State,
				"storeAssociate.address.city":              data.Address.City,
				"storeAssociate.address.zipCode":           data.Address.ZipCode,
				"storeAssociate.stores":                    data.Stores,
				"permissions":                              mapEditPermissions(data.Perimssions),
				"updatedAt":                                time.Now().UTC(),
			},
		}
	case "operation":
		update = bson.M{
			"$set": bson.M{
				"operation.firstName":                 data.FirstName,
				"operation.lastName":                  data.LastName,
				"operation.mobileNumber.dialCode":     data.MobileNumber.DialCode,
				"operation.mobileNumber.number":       data.MobileNumber.Number,
				"operation.pinNumber":                 data.PinNumber,
				"operation.address.mainOfficeAddress": data.Address.MainOfficeAddress,
				"operation.address.address":           data.Address.Address,
				"operation.address.state":             data.Address.State,
				"operation.address.city":              data.Address.City,
				"operation.address.zipCode":           data.Address.ZipCode,
				"operation.stores":                    data.Stores,
				"permissions":                         mapEditPermissions(data.Perimssions),
				"updatedAt":                           time.Now().UTC(),
			},
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.EditUserResDto{
			Status:  false,
			Message: "Invalid Role",
		})
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.EditUserResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		updateRes, err := userColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to update user")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("user not found")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.EditUserResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.EditUserResDto{
		Status:  true,
		Message: "Updated successfully",
	})
}

func mapEditPermissions(entityPermissions *[]commonApis.PermissionsEdit) *[]entity.PermissionsData {
	if entityPermissions == nil {
		return nil
	}

	result := make([]entity.PermissionsData, 0, len(*entityPermissions))

	for _, permission := range *entityPermissions {
		var mappedPermissions []entity.PermissionsEntityPart

		for _, permEntity := range permission.Permissions {
			var subPermissions []entity.SubPermissions
			if permEntity.SubPermissions != nil {
				for _, subPerm := range *permEntity.SubPermissions {
					subPermissions = append(subPermissions, entity.SubPermissions{
						Title: subPerm.Title,
						Tag:   subPerm.Tag,
					})
				}
			}

			mappedPermissions = append(mappedPermissions, entity.PermissionsEntityPart{
				Title:          permEntity.Title,
				Tag:            permEntity.Tag,
				SubPermissions: &subPermissions,
			})
		}

		result = append(result, entity.PermissionsData{
			ToolName:    permission.ToolName,
			Tool:        permission.Tool,
			Permissions: mappedPermissions,
		})
	}

	return &result
}
