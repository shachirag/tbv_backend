package district

import (
	"context"
	"strings"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/dealer"
	"tbvAssistant/dto/admin/district"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var ctx = context.Background()

// @Summary add district
// @Description add district
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
//
// @Param admin body district.AddDistrictReqDto true "Update data of Incident"
// @Produce json
// @Success 200 {object} district.AddDistrictResDto
// @Router /customerAdmin/districts/add-district [post]
func AddDistrict(c *fiber.Ctx) error {
	var (
		districtColl = database.GetCollection("district")
		data         district.AddDistrictReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(district.AddDistrictResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	var existingDistrict entity.DistrictEntity
	err = districtColl.FindOne(ctx, bson.M{"stores": bson.M{"$in": data.StoreIds}}).Decode(&existingDistrict)
	if err == nil {
		var storeNames []string
		cursor, err := database.GetCollection("store").Find(ctx, bson.M{"_id": bson.M{"$in": existingDistrict.Stores}})
		if err != nil {
			return c.Status(500).JSON(district.AddDistrictResDto{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		for cursor.Next(ctx) {
			var store entity.VeryNewStoreEntity
			if err := cursor.Decode(&store); err == nil {
				storeNames = append(storeNames, store.BusinessName)
			}
		}

		if len(storeNames) > 0 {
			return c.Status(400).JSON(district.AddDistrictResDto{
				Status: false,
				Message: "These stores are already assigned to another district (" + existingDistrict.Name + "): " +
					strings.Join(storeNames, ", "),
			})
		}
	} else if err != mongo.ErrNoDocuments {
		return c.Status(500).JSON(district.AddDistrictResDto{
			Status:  false,
			Message: "Failed to check existing districts: " + err.Error(),
		})
	}

	filter := bson.M{
		"name": primitive.Regex{Pattern: data.Name, Options: "i"},
	}

	exists, err := districtColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(district.AddDistrictResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(district.AddDistrictResDto{
			Status:  false,
			Message: "district with this name already exists.",
		})
	}

	districtId := primitive.NewObjectID()
	districtData := entity.DistrictEntity{
		Id:        districtId,
		Name:      data.Name,
		DealerId:  data.DealerId,
		Stores:    data.StoreIds,
		IsDeleted: false,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.AcceptRejectInvitationResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (any, error) {
		_, err = districtColl.InsertOne(sessCtx, districtData)
		if err != nil {
			return nil, err
		}

		var districtBulkOps []mongo.WriteModel
		for _, districtManagerId := range data.DistrictManagerIds {
			userFilter := bson.M{
				"_id": districtManagerId,
			}

			userUpdate := bson.M{
				"$push": bson.M{
					"districtManager.districts": districtId,
				},
			}

			districtBulkOps = append(districtBulkOps, mongo.NewUpdateOneModel().SetFilter(userFilter).SetUpdate(userUpdate))
		}

		if len(districtBulkOps) > 0 {
			_, err = database.GetCollection("user").BulkWrite(sessCtx, districtBulkOps)
			if err != nil {
				return nil, err
			}
		}

		return nil, nil
	}
	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(district.AddDistrictResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(200).JSON(district.AddDistrictResDto{
		Status:  true,
		Message: "District added successfully.",
	})
}
