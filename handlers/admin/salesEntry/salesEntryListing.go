package salesEntry

import (
	"context"
	"math"
	"strconv"
	"strings"
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/dto/customer/sales"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Fetch sales entries
// @Description Fetch sales entries
// @Tags admin
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param salesEntryType query string false "salesEntryType"
// @Produce json
// @Success 200 {object} salesentry.GetSalesEntiresPaginationRes
// @Router /admin/salesEntry/listing [get]
func FetcSalesEntriesWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))
	salesEntryType := c.Query("salesEntryType", "")
	sortBy := c.Query("sortBy", "")
	sortOrder := c.Query("sortOrder", "descending")
	nameFilter := c.Query("Name", "")
	typeFilter := c.Query("Type", "")
	codeFilter := c.Query("Code", "")
	valueFilter := c.Query("Value", "")
	startDate := c.Query("StartDate", "")
	endDate := c.Query("EndDate", "")
	planDropDown := c.Query("Carrier", "")
	commonName := c.Query("CommonName", "")
	sku := c.Query("SKU", "")
	upc := c.Query("UPC", "")
	productId := c.Query("ProductId", "")
	kitt := c.Query("Kitt", "")

	var sortDirection int
	if sortOrder == "ascending" {
		sortDirection = 1
	} else if sortOrder == "descending" {
		sortDirection = -1
	} else {
		sortDirection = -1
	}

	salesEntryColl := database.GetCollection("salesEntry")

	filter := bson.M{
		"type":      salesEntryType,
		"isDeleted": false,
	}

	var sortField string

	var multipleFilter []bson.M
	if salesEntryType == "Model/SKU" {
		sortField = "createdAt"
		if nameFilter != "" {
			names := strings.Split(nameFilter, ",")
			for _, num := range names {
				multipleFilter = append(multipleFilter, bson.M{"modelSku.name": num})
			}
		}
		if typeFilter != "" {
			types := strings.Split(typeFilter, ",")
			for _, num := range types {
				multipleFilter = append(multipleFilter, bson.M{"modelSku.type": num})
			}
		}
		if startDate != "" {
			dates := strings.Split(startDate, ",")
			dateFilters := []bson.M{}
			for _, date := range dates {
				parsedDate, err := parseDate(date)
				if err != nil {
					return c.Status(fiber.StatusBadRequest).JSON(sales.GetSalesPaginationRes{
						Status:  false,
						Message: "Invalid date format. Please use MM/DD/YYYY.",
					})
				}

				startOfDay := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 0, 0, 0, 0, time.UTC)
				endOfDay := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 23, 59, 59, 999999999, time.UTC)

				dateFilters = append(dateFilters, bson.M{"modelSku.startDate": bson.M{"$gte": startOfDay, "$lte": endOfDay}})
			}
			if len(dateFilters) > 0 {
				multipleFilter = append(multipleFilter, bson.M{"$or": dateFilters})
			}
		}
		if endDate != "" {
			dates := strings.Split(endDate, ",")
			dateFilters := []bson.M{}
			for _, date := range dates {
				parsedDate, err := parseDate(date)
				if err != nil {
					return c.Status(fiber.StatusBadRequest).JSON(sales.GetSalesPaginationRes{
						Status:  false,
						Message: "Invalid date format. Please use MM/DD/YYYY.",
					})
				}

				startOfDay := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 0, 0, 0, 0, time.UTC)
				endOfDay := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 23, 59, 59, 999999999, time.UTC)

				dateFilters = append(dateFilters, bson.M{"modelSku.endDate": bson.M{"$gte": startOfDay, "$lte": endOfDay}})
			}
			if len(dateFilters) > 0 {
				multipleFilter = append(multipleFilter, bson.M{"$or": dateFilters})
			}
		}
		if commonName != "" {
			names := strings.Split(commonName, ",")
			for _, num := range names {
				multipleFilter = append(multipleFilter, bson.M{"modelSku.commonName": num})
			}
		}
		if sku != "" {
			skus := strings.Split(sku, ",")
			for _, num := range skus {
				multipleFilter = append(multipleFilter, bson.M{"modelSku.sku": num})
			}
		}
		if kitt != "" {
			kitts := strings.Split(kitt, ",")
			for _, num := range kitts {
				multipleFilter = append(multipleFilter, bson.M{"modelSku.kitt": num})
			}
		}
		if productId != "" {
			productIds := strings.Split(productId, ",")
			for _, num := range productIds {
				multipleFilter = append(multipleFilter, bson.M{"modelSku.productId": num})
			}
		}
		if upc != "" {
			upcs := strings.Split(upc, ",")
			for _, num := range upcs {
				multipleFilter = append(multipleFilter, bson.M{"modelSku.upc": num})
			}
		}
		if sortBy == "CommonName" {
			sortField = "modelSku.commonName"
		}
		if sortBy == "Name" {
			sortField = "modelSku.name"
		}
		if sortBy == "SKU" {
			sortField = "modelSku.sku"
		}
		if sortBy == "UPC" {
			sortField = "modelSku.upc"
		}

		if sortBy == "ProductId" {
			sortField = "modelSku.productId"
		}

		if sortBy == "Kitt" {
			sortField = "modelSku.kitt"
		}
		if sortBy == "Type" {
			sortField = "modelSku.type"
		}
		if sortBy == "StartDate" {
			sortField = "modelSku.startDate"
		}
		if sortBy == "EndDate" {
			sortField = "modelSku.endDate"
		}
	} else if salesEntryType == "Port" {
		sortField = "createdAt"
		if nameFilter != "" {
			names := strings.Split(nameFilter, ",")
			for _, num := range names {
				multipleFilter = append(multipleFilter, bson.M{"port.name": num})
			}
		}
		if typeFilter != "" {
			types := strings.Split(typeFilter, ",")
			for _, num := range types {
				multipleFilter = append(multipleFilter, bson.M{"port.type": num})
			}
		}
		if startDate != "" {
			dates := strings.Split(startDate, ",")
			dateFilters := []bson.M{}
			for _, date := range dates {
				parsedDate, err := parseDate(date)
				if err != nil {
					return c.Status(fiber.StatusBadRequest).JSON(sales.GetSalesPaginationRes{
						Status:  false,
						Message: "Invalid date format. Please use MM/DD/YYYY.",
					})
				}

				startOfDay := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 0, 0, 0, 0, time.UTC)
				endOfDay := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 23, 59, 59, 999999999, time.UTC)

				dateFilters = append(dateFilters, bson.M{"port.startDate": bson.M{"$gte": startOfDay, "$lte": endOfDay}})
			}
			if len(dateFilters) > 0 {
				multipleFilter = append(multipleFilter, bson.M{"$or": dateFilters})
			}
		}
		if endDate != "" {
			dates := strings.Split(endDate, ",")
			dateFilters := []bson.M{}
			for _, date := range dates {
				parsedDate, err := parseDate(date)
				if err != nil {
					return c.Status(fiber.StatusBadRequest).JSON(sales.GetSalesPaginationRes{
						Status:  false,
						Message: "Invalid date format. Please use MM/DD/YYYY.",
					})
				}

				startOfDay := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 0, 0, 0, 0, time.UTC)
				endOfDay := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 23, 59, 59, 999999999, time.UTC)

				dateFilters = append(dateFilters, bson.M{"port.endDate": bson.M{"$gte": startOfDay, "$lte": endOfDay}})
			}
			if len(dateFilters) > 0 {
				multipleFilter = append(multipleFilter, bson.M{"$or": dateFilters})
			}
		}
		if sortBy == "Name" {
			sortField = "port.name"
		}
		if sortBy == "Type" {
			sortField = "port.name"
		}
		if sortBy == "StartDate" {
			sortField = "port.startDate"
		}
		if sortBy == "EndDate" {
			sortField = "port.endDate"
		}
	} else if salesEntryType == "Plan" {
		sortField = "createdAt"
		if nameFilter != "" {
			names := strings.Split(nameFilter, ",")
			for _, num := range names {
				multipleFilter = append(multipleFilter, bson.M{"plan.name": num})
			}
		}
		if typeFilter != "" {
			types := strings.Split(typeFilter, ",")
			for _, num := range types {
				multipleFilter = append(multipleFilter, bson.M{"plan.type": num})
			}
		}
		if codeFilter != "" {
			code := strings.Split(codeFilter, ",")
			for _, num := range code {
				multipleFilter = append(multipleFilter, bson.M{"plan.code": num})
			}
		}
		if valueFilter != "" {
			values := strings.Split(valueFilter, ",")
			var valueFloats []float64
			for _, value := range values {
				if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
					valueFloats = append(valueFloats, floatVal)
				}
			}
			if len(valueFloats) > 0 {
				multipleFilter = append(multipleFilter, bson.M{"plan.value": bson.M{"$in": valueFloats}})
			}
		}
		if startDate != "" {
			dates := strings.Split(startDate, ",")
			dateFilters := []bson.M{}
			for _, date := range dates {
				trimmedDate := strings.TrimSpace(date)
				parsedDate, err := parseDate(trimmedDate)
				if err != nil {
					return c.Status(fiber.StatusBadRequest).JSON(sales.GetSalesPaginationRes{
						Status:  false,
						Message: "Invalid date format. Please use MM/DD/YYYY.",
					})
				}

				startOfDay := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 0, 0, 0, 0, time.UTC)
				endOfDay := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 23, 59, 59, 999999999, time.UTC)

				dateFilters = append(dateFilters, bson.M{"plan.startDate": bson.M{"$gte": startOfDay, "$lte": endOfDay}})
			}
			if len(dateFilters) > 0 {
				multipleFilter = append(multipleFilter, bson.M{"$or": dateFilters})
			}
		}

		if endDate != "" {
			dates := strings.Split(endDate, ",")
			dateFilters := []bson.M{}
			for _, date := range dates {
				parsedDate, err := parseDate(date)
				if err != nil {
					return c.Status(fiber.StatusBadRequest).JSON(sales.GetSalesPaginationRes{
						Status:  false,
						Message: "Invalid date format. Please use MM/DD/YYYY.",
					})
				}

				startOfDay := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 0, 0, 0, 0, time.UTC)
				endOfDay := time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 23, 59, 59, 999999999, time.UTC)

				dateFilters = append(dateFilters, bson.M{"plan.endDate": bson.M{"$gte": startOfDay, "$lte": endOfDay}})
			}
			if len(dateFilters) > 0 {
				multipleFilter = append(multipleFilter, bson.M{"$or": dateFilters})
			}
		}
		if sortBy == "Name" {
			sortField = "plan.name"
		}
		if sortBy == "Code" {
			sortField = "plan.code"
		}
		if sortBy == "Value" {
			sortField = "plan.value"
		}
		if sortBy == "Type" {
			sortField = "plan.name"
		}
		if sortBy == "StartDate" {
			sortField = "plan.startDate"
		}
		if sortBy == "EndDate" {
			sortField = "plan.endDate"
		}
	} else {
		sortField = "updatedAt"
		if planDropDown != "" {
			plans := strings.Split(planDropDown, ",")
			for _, num := range plans {
				multipleFilter = append(multipleFilter, bson.M{"carrier.planDropDown": num})
			}
		}
		if sortBy == "Carrier" {
			sortField = "carrier.planDropDown"
		}
	}

	if len(multipleFilter) > 0 {
		filter["$or"] = multipleFilter
	}

	sortOptions := bson.D{{Key: sortField, Value: sortDirection}}

	findOptions := options.Find()
	findOptions.SetSort(sortOptions)
	findOptions.SetSkip(int64((page - 1) * limit))
	findOptions.SetLimit(int64(limit))
	findOptions.SetCollation(&options.Collation{
		Locale:   "en",
		Strength: 2,
	})

	cursor, err := salesEntryColl.Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(salesentry.GetSalesEntiresPaginationRes{
				Status:  false,
				Message: "salesEntry not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.GetSalesEntiresPaginationRes{
			Status:  false,
			Message: "Failed to fetch salesEntry from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := salesentry.SalesEntiresPaginationResponse{
		Total:           0,
		PerPage:         limit,
		CurrentPage:     page,
		TotalPages:      0,
		SalesEntiresRes: []salesentry.GetSalesEntiresRes{},
	}

	for cursor.Next(ctx) {
		var salesEntryData entity.SalesEntryEntity
		err := cursor.Decode(&salesEntryData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(salesentry.GetSalesEntiresPaginationRes{
				Status:  false,
				Message: "Failed to decode salesEntry data: " + err.Error(),
			})
		}

		salesEntryRes := salesentry.GetSalesEntiresRes{
			Id:   salesEntryData.Id,
			Type: salesEntryData.Type,
		}

		switch salesEntryData.Type {
		case "Plan":
			if salesEntryData.Plan != nil {
				salesEntryRes.Plan = &salesentry.PlanResDto{
					Name:      salesEntryData.Plan.Name,
					Code:      salesEntryData.Plan.Code,
					Value:     salesEntryData.Plan.Value,
					Type:      salesEntryData.Plan.Type,
					StartDate: salesEntryData.Plan.StartDate,
					EndDate:   salesEntryData.Plan.EndDate,
				}
			}
		case "Model/SKU":
			if salesEntryData.ModelSku != nil {
				salesEntryRes.ModelSku = &salesentry.ModelSkuResDto{
					CommonName: salesEntryData.ModelSku.CommonName,
					Name:       salesEntryData.ModelSku.Name,
					Sku:        salesEntryData.ModelSku.Sku,
					Upc:        salesEntryData.ModelSku.Upc,
					ProductId:  salesEntryData.ModelSku.ProductId,
					SrpCost:    salesEntryData.ModelSku.SrpCost,
					Kitt:       salesEntryData.ModelSku.Kitt,
					Type:       salesEntryData.ModelSku.Type,
					StartDate:  salesEntryData.ModelSku.StartDate,
					EndDate:    salesEntryData.ModelSku.EndDate,
				}
			}
		case "Carrier":
			if salesEntryData.Career != nil {
				salesEntryRes.Career = &salesentry.CareerResDto{
					PlanDropDown: salesEntryData.Career.PlanDropDown,
				}
			}
		case "Port":
			if salesEntryData.Port != nil {
				salesEntryRes.Port = &salesentry.PortResDto{
					Name:      salesEntryData.Port.Name,
					Type:      salesEntryData.Port.Type,
					StartDate: salesEntryData.Port.StartDate,
					EndDate:   salesEntryData.Port.EndDate,
				}
			}
		}

		response.SalesEntiresRes = append(response.SalesEntiresRes, salesEntryRes)

	}

	totalCount, err := salesEntryColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.GetSalesEntiresPaginationRes{
			Status:  false,
			Message: "Failed to count salesEntries: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := salesentry.GetSalesEntiresPaginationRes{
		Status:  true,
		Message: "Sales Entries fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}

func parseDate(dateStr string) (time.Time, error) {
	const layout = "01/02/2006"
	return time.Parse(layout, dateStr)
}
