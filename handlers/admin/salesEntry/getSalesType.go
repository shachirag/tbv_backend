package salesEntry

import (
	"fmt"
	"tbvAssistant/database"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Struct for handling custom responses
type GetSalesCustomResponse struct {
	Stores []StoreResponse `json:"response,omitempty"`
}

type StoreResponse struct {
	Id    primitive.ObjectID `json:"id,omitempty"`
	Type  string             `json:"type,omitempty"`
	Date  time.Time          `json:"date,omitempty"`
	Value float64            `json:"value,omitempty"`
}

// @Summary Fetch sales
// @Description Fetch sales
// @Tags customer
// @Accept application/json
//
// @Param Authorization header string true "Authentication header"
// @Param type query string false "type (e.g., storeName, plan, carrier, etc.)"
//
// @Produce json
// @Success 200 {object} sales.GetSalesCustomResponse
// @Router /customer/sales/all-sale-type [get]
func GetAllSalesWithCustomResponse(c *fiber.Ctx) error {
	typeParam := c.Query("type", "")
	saleType := c.Query("saleType", "")

	salesColl := database.GetCollection("salesEntry")

	filter := bson.M{
		"isDeleted": false,
		"type":      saleType,
	}

	findOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := salesColl.Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  false,
				"message": "No sales data found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch sales from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	carriersMap := make(map[primitive.ObjectID]string)
	planNameMap := make(map[primitive.ObjectID]string)
	planCodeMap := make(map[primitive.ObjectID]string)
	planValueMap := make(map[primitive.ObjectID]float64)
	planTypeMap := make(map[primitive.ObjectID]string)
	planStartDateMap := make(map[time.Time]struct{})
	planEndDateMap := make(map[time.Time]struct{})
	modelCommonMap := make(map[primitive.ObjectID]string)
	modelNameMap := make(map[primitive.ObjectID]string)
	modelKittMap := make(map[primitive.ObjectID]string)
	modelTypeMap := make(map[primitive.ObjectID]string)
	srpCostMap := make(map[primitive.ObjectID]float64)
	modelSkuMap := make(map[primitive.ObjectID]string)
	modelUpcMap := make(map[primitive.ObjectID]string)
	modelProductIdMap := make(map[primitive.ObjectID]string)
	modelStartDateMap := make(map[time.Time]struct{})
	modelEndDateMap := make(map[time.Time]struct{})
	portNameMap := make(map[primitive.ObjectID]string)
	portTypeMap := make(map[primitive.ObjectID]string)
	portStartDateMap := make(map[time.Time]struct{})
	portEndDateMap := make(map[time.Time]struct{})

	for cursor.Next(ctx) {
		var salesData entity.SalesEntryEntity
		err := cursor.Decode(&salesData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  false,
				"message": "Failed to decode sales data: " + err.Error(),
			})
		}
		if saleType == "Carrier" {
			if salesData.Career.PlanDropDown != "" {
				carriersMap[salesData.Id] = salesData.Career.PlanDropDown
			}
		}
		if saleType == "Plan" {
			if salesData.Plan.Code != "" {
				planNameMap[salesData.Id] = salesData.Plan.Name
				planCodeMap[salesData.Id] = salesData.Plan.Code
				planValueMap[salesData.Id] = salesData.Plan.Value
				planTypeMap[salesData.Id] = salesData.Plan.Type
				planStartDateMap[salesData.Plan.StartDate] = struct{}{}
				planEndDateMap[salesData.Plan.EndDate] = struct{}{}

			}
		}
		if saleType == "Model/SKU" {
			modelCommonMap[salesData.Id] = salesData.ModelSku.CommonName
			modelNameMap[salesData.Id] = salesData.ModelSku.Name
			modelSkuMap[salesData.Id] = salesData.ModelSku.Sku
			modelUpcMap[salesData.Id] = salesData.ModelSku.Upc
			modelProductIdMap[salesData.Id] = salesData.ModelSku.ProductId
			modelKittMap[salesData.Id] = salesData.ModelSku.Kitt
			modelTypeMap[salesData.Id] = salesData.ModelSku.Type
			srpCostMap[salesData.Id] = salesData.ModelSku.SrpCost
			modelStartDateMap[salesData.ModelSku.StartDate] = struct{}{}
			modelEndDateMap[salesData.ModelSku.EndDate] = struct{}{}
		}
		if saleType == "Port" {
			portNameMap[salesData.Id] = salesData.Port.Name
			portTypeMap[salesData.Id] = salesData.Port.Type
			portStartDateMap[salesData.Port.StartDate] = struct{}{}
			portEndDateMap[salesData.Port.EndDate] = struct{}{}
		}
	}

	customResponse := GetSalesCustomResponse{}

	switch saleType {
	case "Carrier":
		switch typeParam {
		case "Carrier":
			uniqueCarriers := map[string]bool{}
			for id, plan := range carriersMap {
				if !uniqueCarriers[plan] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: plan,
					})
					uniqueCarriers[plan] = true
				}
			}
		}
	case "Model/SKU":
		switch typeParam {
		case "CommonName":
			uniqueCommonNames := map[string]bool{}
			for id, commonName := range modelCommonMap {
				if !uniqueCommonNames[commonName] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: commonName,
					})
					uniqueCommonNames[commonName] = true
				}
			}
		case "Name":
			uniqueNames := map[string]bool{}
			for id, name := range modelNameMap {
				if !uniqueNames[name] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: name,
					})
					uniqueNames[name] = true
				}
			}
		case "SKU":
			uniqueSkus := map[string]bool{}
			for id, sku := range modelSkuMap {
				if !uniqueSkus[sku] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: sku,
					})
					uniqueSkus[sku] = true
				}
			}
		case "UPC":
			uniqueUpcs := map[string]bool{}
			for id, upc := range modelUpcMap {
				if !uniqueUpcs[upc] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: upc,
					})
					uniqueUpcs[upc] = true
				}
			}
		case "ProductId":
			uniqueProductIds := map[string]bool{}
			for id, productId := range modelProductIdMap {
				if !uniqueProductIds[productId] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: productId,
					})
					uniqueProductIds[productId] = true
				}
			}
		case "SrpCost":
			uniqueSrpCosts := map[float64]bool{}
			for id, srpCost := range srpCostMap {
				if !uniqueSrpCosts[srpCost] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:    id,
						Value: srpCost,
					})
					uniqueSrpCosts[srpCost] = true
				}
			}
		case "Kitt":
			uniqueKitts := map[string]bool{}
			for id, kitt := range modelKittMap {
				if !uniqueKitts[kitt] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: kitt,
					})
					uniqueKitts[kitt] = true
				}
			}
		case "Type":
			uniqueTypes := map[string]bool{}
			for id, modelType := range modelTypeMap {
				if !uniqueTypes[modelType] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: modelType,
					})
					uniqueTypes[modelType] = true
				}
			}
		case "StartDate":
			uniqueDates := map[string]bool{}
			for planStartDate := range modelStartDateMap {
				dateStr := planStartDate.Format("2006-01-02")
				if !uniqueDates[dateStr] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Date: planStartDate,
					})
					uniqueDates[dateStr] = true
				}
			}
		case "EndDate":
			uniqueDates := map[string]bool{}
			for planEndDate := range modelEndDateMap {
				dateStr := planEndDate.Format("2006-01-02")
				if !uniqueDates[dateStr] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Date: planEndDate,
					})
					uniqueDates[dateStr] = true
				}
			}
		}
	case "Plan":
		switch typeParam {
		case "Name":
			uniqueNames := map[string]bool{}
			for id, planCode := range planNameMap {
				if !uniqueNames[planCode] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: planCode,
					})
					uniqueNames[planCode] = true
				}
			}
		case "Code":
			uniqueNames := map[string]bool{}
			for id, planCode := range planCodeMap {
				if !uniqueNames[planCode] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: planCode,
					})
					uniqueNames[planCode] = true
				}
			}
		case "Value":
			uniqueValues := map[string]bool{}
			for id, planValue := range planValueMap {
				valueStr := fmt.Sprintf("%f", planValue)
				if !uniqueValues[valueStr] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:    id,
						Value: planValue,
					})
					uniqueValues[valueStr] = true
				}
			}
		case "Type":
			uniqueTypes := map[string]bool{}
			for id, planType := range planTypeMap {
				if !uniqueTypes[planType] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: planType,
					})
					uniqueTypes[planType] = true
				}
			}
		case "StartDate":
			uniqueDates := map[string]bool{}
			for planStartDate := range planStartDateMap {
				dateStr := planStartDate.Format("2006-01-02")
				if !uniqueDates[dateStr] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Date: planStartDate,
					})
					uniqueDates[dateStr] = true
				}
			}
		case "EndDate":
			uniqueDates := map[string]bool{}
			for planEndDate := range planEndDateMap {
				dateStr := planEndDate.Format("2006-01-02")
				if !uniqueDates[dateStr] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Date: planEndDate,
					})
					uniqueDates[dateStr] = true
				}
			}
		}
	case "Port":
		switch typeParam {
		case "Name":
			uniqueNames := map[string]bool{}
			for id, portName := range portNameMap {
				if !uniqueNames[portName] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: portName,
					})
					uniqueNames[portName] = true
				}
			}
		case "Type":
			uniqueTypes := map[string]bool{}
			for id, portType := range portTypeMap {
				if !uniqueTypes[portType] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Id:   id,
						Type: portType,
					})
					uniqueTypes[portType] = true
				}
			}
		case "StartDate":
			uniqueDates := map[string]bool{}
			for planStartDate := range portStartDateMap {
				dateStr := planStartDate.Format("2006-01-02")
				if !uniqueDates[dateStr] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Date: planStartDate,
					})
					uniqueDates[dateStr] = true
				}
			}
		case "EndDate":
			uniqueDates := map[string]bool{}
			for planEndDate := range portEndDateMap {
				dateStr := planEndDate.Format("2006-01-02")
				if !uniqueDates[dateStr] {
					customResponse.Stores = append(customResponse.Stores, StoreResponse{
						Date: planEndDate,
					})
					uniqueDates[dateStr] = true
				}
			}
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Sales data fetched successfully",
		"data":    customResponse,
	})
}
