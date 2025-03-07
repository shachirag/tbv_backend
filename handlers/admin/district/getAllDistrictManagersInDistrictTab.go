package district

import (
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/district"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch stores
// @Description Fetch stores
// @Tags district
// @Accept application/json
// @Produce json
// @Param roleId query string false "roleId"
// @Param search query string false "search"
// @Success 200 {object} district.GetDistrictManagersRes
// @Router /customerAdmin/districts/get-unused-district-managers [get]
func FetchDistrictManagersInDistrictTab(c *fiber.Ctx) error {
	userColl := database.GetCollection("user")

	roleId := c.Query("roleId", "")
	if roleId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(district.GetDistrictManagersRes{
			Status:  false,
			Message: "roleId is required",
		})
	}

	roleObjID, err := primitive.ObjectIDFromHex(roleId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(district.GetDistrictManagersRes{
			Status:  false,
			Message: "Invalid roleId format",
		})
	}

	var user entity.VeryUserEntity
	err = userColl.FindOne(ctx, bson.M{"_id": roleObjID}).Decode(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.GetDistrictManagersRes{
			Status:  false,
			Message: "Failed to fetch user: " + err.Error(),
		})
	}

	stores := []primitive.ObjectID{}
	if user.Dealer != nil {
		stores = user.Dealer.Stores
	}

	if len(stores) == 0 {
		return c.Status(fiber.StatusOK).JSON(district.GetDistrictManagersRes{
			Status:  true,
			Message: "No stores associated with this roleId",
		})
	}

	filter := bson.M{
		"status.isDeleted": false,
		"status.isBlocked": false,
		"status.registration.registrationRequestStatus": "accepted",
		"districtManager.stores":                        bson.M{"$in": stores},
	}

	cursor, err := userColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.GetDistrictManagersRes{
			Status:  false,
			Message: "Failed to fetch district managers: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var districtManagers []district.DistrictManagersRes
	for cursor.Next(ctx) {
		var districtManager entity.VeryUserEntity
		if err := cursor.Decode(&districtManager); err != nil {
			return c.Status(fiber.StatusOK).JSON(district.GetDistrictManagersRes{
				Status:  true,
				Message: "failed to decode district managers",
			})
		}

		name := ""
		if districtManager.DistrictManager != nil {
			name = districtManager.DistrictManager.FirstName + " " + districtManager.DistrictManager.LastName
		}

		districtManagers = append(districtManagers, district.DistrictManagersRes{
			Id:   districtManager.Id,
			Name: name,
		})
	}

	return c.Status(fiber.StatusOK).JSON(district.GetDistrictManagersRes{
		Status:              true,
		Message:             "Data fetched successfully",
		DistrictManagersRes: districtManagers,
	})
}
