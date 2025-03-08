package salesEntry

import (
	"errors"
	"fmt"
	"strconv"
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary edit sales entry
// @Description edit sales entry
// @Tags admin
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body salesentry.EditSalesEntryReqDto true "Update sales entry"
// @Param salesEntryId query string true "salesEntryId"
// @Produce json
// @Success 200 {object} salesentry.EditSalesEntryResDto
// @Router /admin/salesEntry/edit [put]
func UpdateSalesEntry(c *fiber.Ctx) error {

	var (
		salesEntryColl = database.GetCollection("salesEntry")
		data           salesentry.EditSalesEntryReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(salesentry.EditSalesEntryResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	salesEntryId := c.Query("salesEntryId", "")
	if salesEntryId == "" {
		return c.Status(fiber.StatusNotFound).JSON(salesentry.EditSalesEntryResDto{
			Status:  false,
			Message: "salesEntryId is mandatory",
		})
	}

	id, err := primitive.ObjectIDFromHex(salesEntryId)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(salesentry.EditSalesEntryResDto{
			Status:  false,
			Message: "salesEntryId is mandatory",
		})
	}

	filter := bson.M{"_id": id}

	var salesEntry entity.SalesEntryEntity
	err = database.GetCollection("salesEntry").FindOne(ctx, filter).Decode(&salesEntry)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(salesentry.EditSalesEntryResDto{
				Status:  false,
				Message: "salesEntry not Found",
			})
		}
		return c.Status(fiber.StatusNotFound).JSON(salesentry.EditSalesEntryResDto{
			Status:  false,
			Message: "internal server error",
		})
	}

	update := bson.M{
		"$set": bson.M{
			"updatedAt": time.Now().UTC(),
		},
	}

	const layout = "01/02/2006"
	var startDate time.Time

	if data.Type != "" {
		update["$set"].(bson.M)["type"] = data.Type
	}

	if data.Plan != nil {
		startDate, err = time.Parse(layout, data.Plan.StartDate)
		if err != nil {
			return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid start date format: %v", err),
			})
		}
		endDate, err := time.Parse(layout, data.Plan.EndDate)
		if err != nil {
			return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid end date format: %v", err),
			})
		}
		conflictFilter := bson.M{
			"_id":            bson.M{"$ne": id},
			"plan.startDate": bson.M{"$lte": endDate},
			"plan.endDate":   bson.M{"$gte": startDate},
			"plan.name":      primitive.Regex{Pattern: data.Plan.Name, Options: "i"},
			"plan.code":      primitive.Regex{Pattern: data.Plan.Code, Options: "i"},
			"isDeleted":      false,
		}

		conflictCount, err := salesEntryColl.CountDocuments(ctx, conflictFilter)
		if err != nil {
			return c.Status(500).JSON(salesentry.EditSalesEntryResDto{
				Status:  false,
				Message: "Failed to check plan conflicts",
			})
		}

		if conflictCount > 0 {
			return c.Status(400).JSON(salesentry.EditSalesEntryResDto{
				Status: false,
				Message: fmt.Sprintf(
					"A plan with the name '%s' and code '%s' already exists in the date range from '%s' to '%s'.",
					data.Plan.Name,
					data.Plan.Code,
					data.Plan.StartDate,
					data.Plan.EndDate,
				),
			})
		}
		update["$set"].(bson.M)["plan"] = bson.M{
			"name":      data.Plan.Name,
			"code":      data.Plan.Code,
			"value":     data.Plan.Value,
			"type":      data.Plan.Type,
			"startDate": startDate,
			"endDate":   endDate,
		}
	}

	if data.ModelSku != nil {
		startDate, err := time.Parse(layout, data.ModelSku.StartDate)
		if err != nil {
			return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid start date format: %v", err),
			})
		}
		endDate, err := time.Parse(layout, data.ModelSku.EndDate)
		if err != nil {
			return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid end date format: %v", err),
			})
		}
		filter := bson.M{
			"_id":          bson.M{"$ne": id},
			"modelSku.sku": primitive.Regex{Pattern: data.ModelSku.Sku, Options: "i"},
			"modelSku.upc": primitive.Regex{Pattern: data.ModelSku.Upc, Options: "i"},
			"$or": []bson.M{
				{"modelSku.startDate": bson.M{"$lte": endDate, "$gte": startDate}},
				{"modelSku.endDate": bson.M{"$gte": startDate, "$lte": endDate}},
				{"modelSku.startDate": bson.M{"$lte": startDate}, "modelSku.endDate": bson.M{"$gte": endDate}},
				{"modelSku.startDate": bson.M{"$gte": startDate}, "modelSku.endDate": bson.M{"$lte": endDate}},
			},
			"isDeleted": false,
		}

		conflictCount, err := salesEntryColl.CountDocuments(ctx, filter)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddSalesEntryResDto{
				Status:  false,
				Message: "Failed to check existing plans: " + err.Error(),
			})
		}

		if conflictCount > 0 {
			return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
				Status: false,
				Message: fmt.Sprintf(
					"A Model/Sku with the sku '%s' and upc '%s' already exists in the date range from '%s' to '%s'.",
					data.ModelSku.Sku,
					data.ModelSku.Upc,
					data.ModelSku.StartDate,
					data.ModelSku.EndDate,
				),
			})
		}
		update["$set"].(bson.M)["modelSku"] = bson.M{
			"commonName": data.ModelSku.CommonName,
			"name":       data.ModelSku.Name,
			"sku":        data.ModelSku.Sku,
			"upc":        data.ModelSku.Upc,
			"productId":  data.ModelSku.ProductId,
			"kitt":       data.ModelSku.Kitt,
			"type":       data.ModelSku.Type,
			"startDate":  startDate,
			"endDate":    endDate,
		}
	}

	if data.Career != nil {

		if data.Career.PlanDropDown != salesEntry.Career.PlanDropDown {
			existingFilter := bson.M{
				"carrier.planDropDown": primitive.Regex{Pattern: data.Career.PlanDropDown, Options: "i"},
				"isDeleted":            false,
			}
			var existingSalesEntry entity.SalesEntryEntity
			err = database.GetCollection("salesEntry").FindOne(ctx, existingFilter).Decode(&existingSalesEntry)
			if err == nil {
				return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
					Status:  false,
					Message: fmt.Sprintf("Carrier with the same name (%v) already exists", data.Career.PlanDropDown),
				})
			}
			if err != mongo.ErrNoDocuments {
				return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
					Status:  false,
					Message: "Failed to check existing sales entry",
				})
			}
		}

		update["$set"].(bson.M)["carrier"] = bson.M{
			"planDropDown": data.Career.PlanDropDown,
		}
	}

	if data.Port != nil {
		startDate, err = time.Parse(layout, data.Port.StartDate)
		if err != nil {
			return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid start date format: %v", err),
			})
		}
		endDate, err := time.Parse(layout, data.Port.EndDate)
		if err != nil {
			return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
				Status:  false,
				Message: fmt.Sprintf("Invalid end date format: %v", err),
			})
		}
		filter := bson.M{
			"_id":       bson.M{"$ne": id},
			"port.name": primitive.Regex{Pattern: data.Port.Name, Options: "i"},
			"$or": []bson.M{
				{"port.startDate": bson.M{"$lte": endDate, "$gte": startDate}},
				{"port.endDate": bson.M{"$gte": startDate, "$lte": endDate}},
				{"port.startDate": bson.M{"$lte": startDate}, "port.endDate": bson.M{"$gte": endDate}},
				{"port.startDate": bson.M{"$gte": startDate}, "port.endDate": bson.M{"$lte": endDate}},
			},
			"isDeleted": false,
		}

		conflictCount, err := salesEntryColl.CountDocuments(ctx, filter)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddSalesEntryResDto{
				Status:  false,
				Message: "Failed to check existing plans: " + err.Error(),
			})
		}

		if conflictCount > 0 {
			return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
				Status: false,
				Message: fmt.Sprintf(
					"A Port with the name '%s' already exists in the date range from '%s' to '%s'.",
					data.Port.Name,
					data.Port.StartDate,
					data.Port.EndDate,
				),
			})
		}
		update["$set"].(bson.M)["port"] = bson.M{
			"name":      data.Port.Name,
			"type":      data.Port.Type,
			"startDate": startDate,
			"endDate":   endDate,
		}
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.EditSalesEntryResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		updateRes, err := salesEntryColl.UpdateOne(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to update sales entry")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("no sales entry found")
		}

		if data.ModelSku != nil {
			modelSkuUpdate := bson.M{
				"$set": bson.M{
					"modelSku.commonName": data.ModelSku.CommonName,
				},
			}
			modelSkuFilter := bson.M{"modelSku.id": id}
			_, err := database.GetCollection("sale").UpdateOne(sessCtx, modelSkuFilter, modelSkuUpdate)
			if err != nil {
				return nil, errors.New("failed to update model SKU")
			}
		}

		if data.Port != nil {
			portUpdate := bson.M{
				"$set": bson.M{
					"port.name": data.Port.Name,
				},
			}
			portFilter := bson.M{"port.id": id}
			_, err := database.GetCollection("sale").UpdateOne(sessCtx, portFilter, portUpdate)
			if err != nil {
				return nil, errors.New("failed to update port")
			}
		}

		value, err := strconv.ParseFloat(data.Plan.Value, 64)
		if err != nil {
			return nil, errors.New("failed to convert float")
		}

		if data.Plan != nil {
			planUpdate := bson.M{
				"$set": bson.M{
					"plan.name":  data.Plan.Name,
					"plan.value": value,
				},
			}
			planFilter := bson.M{"plan.id": id}
			_, err := database.GetCollection("sale").UpdateOne(sessCtx, planFilter, planUpdate)
			if err != nil {
				return nil, errors.New("failed to update plan")
			}
		}

		if data.Career != nil {
			careerUpdate := bson.M{
				"$set": bson.M{
					"carrier.name": data.Career.PlanDropDown,
				},
			}
			careerFilter := bson.M{"carrier.id": id}

			_, err := database.GetCollection("sale").UpdateOne(sessCtx, careerFilter, careerUpdate)
			if err != nil {
				return nil, errors.New("failed to update carrier")
			}

		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.EditSalesEntryResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.EditSalesEntryResDto{
		Status:  true,
		Message: "Sales Entry updated successfully",
	})
}
