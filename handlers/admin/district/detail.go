package district

import (
	"tbvAssistant/database"
	district "tbvAssistant/dto/admin/district"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch district detail
// @Description Fetch district detail
// @Tags admin
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Param districtId query string true "districtId"
// @Produce json
// @Success 200 {object} district.DistrictDetailResDto
// @Router /customerAdmin/districts/get-district-detail [get]
func FetchDistrictById(c *fiber.Ctx) error {
	districtId := c.Query("districtId", "")
	if districtId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictDetailResDto{
			Status:  false,
			Message: "districtId is mandatory",
		})
	}

	districtObjId, err := primitive.ObjectIDFromHex(districtId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictDetailResDto{
			Status:  false,
			Message: "Invalid districtId format",
		})
	}

	var districtData entity.DistrictEntity
	districtColl := database.GetCollection("district")
	err = districtColl.FindOne(ctx, bson.M{"_id": districtObjId}).Decode(&districtData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(district.DistrictDetailResDto{
				Status:  false,
				Message: "District not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictDetailResDto{
			Status:  false,
			Message: "Failed to fetch district data: " + err.Error(),
		})
	}

	var dealerData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": districtData.DealerId}).Decode(&dealerData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(district.DistrictListingResDto{
			Status:  false,
			Message: "Failed to get dealer",
		})
	}

	dealerFirstName := ""
	dealerLastName := ""
	if dealerData.Dealer != nil {
		dealerFirstName = dealerData.Dealer.FirstName
		dealerLastName = dealerData.Dealer.LastName
	}

	storeColl := database.GetCollection("store")
	var stores []entity.StoreEntity
	if len(districtData.Stores) > 0 {
		cursor, err := storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": districtData.Stores}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictDetailResDto{
				Status:  false,
				Message: "Failed to fetch stores: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		if err = cursor.All(ctx, &stores); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictDetailResDto{
				Status:  false,
				Message: "Failed to decode store data: " + err.Error(),
			})
		}
	}
	var storeRes []district.Stores
	for _, store := range stores {
		storeRes = append(storeRes, district.Stores{
			Id:   store.Id,
			Name: store.BusinessName,
		})
	}

	var districtManagerRes []district.DistrictManagers
	if len(districtData.Stores) > 0 {
		var districtManagers []entity.VeryUserEntity
		cursor, err := database.GetCollection("user").Find(ctx, bson.M{"districtManager.stores": bson.M{"$in": districtData.Stores}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictDetailResDto{
				Status:  false,
				Message: "Failed to fetch district managers: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		if err = cursor.All(ctx, &districtManagers); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(district.DistrictDetailResDto{
				Status:  false,
				Message: "Failed to decode district managers: " + err.Error(),
			})
		}

		for _, manager := range districtManagers {
			districtManagerFirstName := ""
			districtManagerLastName := ""
			if manager.DistrictManager != nil {
				districtManagerFirstName = manager.DistrictManager.FirstName
				districtManagerLastName = manager.DistrictManager.LastName
			}
			districtManagerRes = append(districtManagerRes, district.DistrictManagers{
				Id:   manager.Id,
				Name: districtManagerFirstName + " " + districtManagerLastName,
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(district.DistrictDetailResDto{
		Status:  true,
		Message: "District data retrieved successfully",
		DistrictDetailRes: district.DistrictDetailRes{
			Id:   districtData.Id,
			Name: districtData.Name,
			Dealer: district.Dealer{
				Id:   districtData.DealerId,
				Name: dealerFirstName + " " + dealerLastName,
			},
			DistrictManagers: districtManagerRes,
			Stores:           storeRes,
		},
	})
}
