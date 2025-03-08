package salesEntry

import (
	"fmt"
	"log"
	"strconv"
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary add sales entry
// @Description add sales entry
// @Tags admin
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body salesentry.AddSalesEntryReqDto true "add ales entry"
// @Produce json
// @Success 200 {object} salesentry.AddSalesEntryResDto
// @Router /admin/salesEntry/add [post]
func AddSalesEntry(c *fiber.Ctx) error {

	var (
		salesEntryColl = database.GetCollection("salesEntry")
		salesEntryData entity.SalesEntryEntity
		data           salesentry.AddSalesEntryReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddSalesEntryResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	id := primitive.NewObjectID()
	salesEntryData = entity.SalesEntryEntity{
		Id:        id,
		Type:      data.Type,
		IsDeleted: false,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	switch data.Type {
	case "Plan", "Carrier", "Port":
		filter := bson.M{"type": data.Type, "isDeleted": false}
		var serialNumber int32
		options := options.FindOne().SetSort(bson.D{{Key: "serialNumber", Value: 1}})
		var existingEntry entity.SalesEntryEntity
		err := salesEntryColl.FindOne(ctx, filter, options).Decode(&existingEntry)
		if err == mongo.ErrNoDocuments {
			serialNumber = 1
		} else if err != nil {
			return c.Status(500).JSON(salesentry.AddSalesEntryResDto{
				Status:  false,
				Message: fmt.Sprintf("Failed to find lowest serial number: %v", err),
			})
		} else {
			if existingEntry.SerialNumber != nil {
				serialNumber = *existingEntry.SerialNumber - 1
			} else {
				serialNumber = 1
			}
		}

		salesEntryData.SerialNumber = &serialNumber
	}

	const layout = "01/02/2006"

	switch data.Type {
	case "Plan":
		if data.Plan != nil {
			startDate, err := time.Parse(layout, data.Plan.StartDate)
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
			filter := bson.M{
				"plan.name": primitive.Regex{Pattern: data.Plan.Name, Options: "i"},
				"plan.code": primitive.Regex{Pattern: data.Plan.Code, Options: "i"},
				"$or": []bson.M{
					{"plan.startDate": bson.M{"$lte": endDate, "$gte": startDate}},
					{"plan.endDate": bson.M{"$gte": startDate, "$lte": endDate}},
					{"plan.startDate": bson.M{"$lte": startDate}, "plan.endDate": bson.M{"$gte": endDate}},
					{"plan.startDate": bson.M{"$gte": startDate}, "plan.endDate": bson.M{"$lte": endDate}},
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
						"A plan with the name '%s' and code '%s' already exists in the date range from '%s' to '%s'.",
						data.Plan.Name,
						data.Plan.Code,
						data.Plan.StartDate,
						data.Plan.EndDate,
					),
				})
			}

			value, err := strconv.ParseFloat(data.Plan.Value, 64)
			if err != nil {
				log.Println("Error converting to float64:", err)
			}
			salesEntryData.Plan = &entity.PlanEntity{
				Name:      data.Plan.Name,
				Code:      data.Plan.Code,
				Value:    value,
				Type:      data.Plan.Type,
				StartDate: startDate,
				EndDate:   endDate,
			}
		}
	case "Model/SKU":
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
			salesEntryData.ModelSku = &entity.ModelSkuEntity{
				CommonName: data.ModelSku.CommonName,
				Name:       data.ModelSku.Name,
				Sku:        data.ModelSku.Sku,
				Upc:        data.ModelSku.Upc,
				ProductId:  data.ModelSku.ProductId,
				Kitt:       data.ModelSku.Kitt,
				Type:       data.ModelSku.Type,
				StartDate:  startDate,
				EndDate:    endDate,
			}
		}
	case "Carrier":
		if data.Career != nil {

			filter := bson.M{"carrier.planDropDown": primitive.Regex{Pattern: data.Career.PlanDropDown, Options: "i"}, "isDeleted": false}
			count, err := salesEntryColl.CountDocuments(ctx, filter)
			if err != nil {
				return c.Status(500).JSON(salesentry.AddSalesEntryResDto{
					Status:  false,
					Message: "Failed to check existing carriers: " + err.Error(),
				})
			}

			if count > 0 {
				return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
					Status:  false,
					Message: fmt.Sprintf("Carrier with the same name (%v) already exists", data.Career.PlanDropDown),
				})
			}

			salesEntryData.Career = &entity.CareerEntity{
				PlanDropDown: data.Career.PlanDropDown,
			}
		}
	case "Port":
		if data.Port != nil {
			startDate, err := time.Parse(layout, data.Port.StartDate)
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
			salesEntryData.Port = &entity.PortEntity{
				Name:      data.Port.Name,
				Type:      data.Port.Type,
				StartDate: startDate,
				EndDate:   endDate,
			}
		}
	default:
		return c.Status(400).JSON(salesentry.AddSalesEntryResDto{
			Status:  false,
			Message: "Invalid sales entry type",
		})
	}

	_, err = salesEntryColl.InsertOne(ctx, salesEntryData)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddSalesEntryResDto{
			Status:  false,
			Message: "Failed to insert salesEntry data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.AddSalesEntryResDto{
		Status:  true,
		Message: "Sales Entry added successfully",
	})
}
