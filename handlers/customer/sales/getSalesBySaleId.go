package sales

import (
	"fmt"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary get sales by saleId
// @Description get sales by saleId
// @Tags customer
// @Accept application/json
// @Param saleId query string true "saleId"
// @Produce json
// @Success 200 {object} sales.GetSalesBySaleIdRes
// @Router /customer/sales/get-sales-by-salesId [get]
func FetchSalesBySaleId(c *fiber.Ctx) error {
	saleColl := database.GetCollection("sale")

	saleId := c.Query("saleId", "")

	saleFilter := bson.M{"saleId": saleId}
	sortOptions := options.Find().SetSort(bson.M{"line": 1})
	cursor, err := saleColl.Find(ctx, saleFilter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesBySaleIdRes{
			Status:  false,
			Message: "Failed to fetch career data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var salesData []entity.SalesEntity
	if err := cursor.All(ctx, &salesData); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesBySaleIdRes{
			Status:  false,
			Message: "Error retrieving sale data: " + err.Error(),
		})
	}

	var allSales []sales.SalesBySaleIdResponse
	for _, sale := range salesData {
		var pins, notes string
		if sale.Pins != nil {
			pins = *sale.Pins
		}
		if sale.Notes != nil {
			notes = *sale.Notes
		}
		allSales = append(allSales, sales.SalesBySaleIdResponse{
			Id:            sale.Id,
			CustomerId:    sale.Customer.Id,
			Line:          sale.Line,
			VpOrderNumber: sale.VpOrderNumber,
			ModelSku: sales.ModelSkuReq{
				Id:   sale.ModelSku.Id,
				Name: sale.ModelSku.CommonName,
			},
			DisplayDate: sale.DisplayedDate,
			Imei:        sale.Imei,
			Sim:         sale.Sim,
			IdVerify:    sale.IdVerify,
			Autopay:     sale.Autopay,
			Carrier: sales.Carrier{
				Id:   sale.Career.Id,
				Name: sale.Career.Name,
			},
			Port: sales.PortReq{
				Id:   sale.Port.Id,
				Name: sale.Port.Name,
			},
			Plan: sales.PlanReq{
				Id:    sale.Plan.Id,
				Name:  sale.Plan.Name,
				Value: sale.Plan.Value,
			},
			Monthly:    sale.Monthly,
			Today:      sale.Today,
			Type:       sale.Type,
			Pins:       &pins,
			Notes:      &notes,
			Number:     sale.Number,
			Protection: sale.Protection,
		})
	}

	// fmt.Print(allSales, "============")

	var customerData entity.CustomerEntity
	customerColl := database.GetCollection("customer")

	fmt.Println("==", allSales[0].CustomerId)

	err = customerColl.FindOne(ctx, bson.M{"_id": allSales[0].CustomerId}).Decode(&customerData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(sales.GetSalesBySaleIdRes{
				Status:  false,
				Message: "Customer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesBySaleIdRes{
			Status:  false,
			Message: "Failed to fetch customer from MongoDB: " + err.Error(),
		})
	}

	if len(allSales) == 0 {
		return c.Status(fiber.StatusOK).JSON(sales.GetSalesBySaleIdRes{
			Status:  true,
			Message: "No sale found",
			CustomerData: sales.CustomerNewRes{
				Id:      customerData.Id,
				Name:    customerData.FirstName + " " + customerData.LastName,
				Email:   customerData.Email,
				Address: customerData.Address,
			},
			Data: []sales.SalesBySaleIdResponse{},
		})
	}

	response := sales.GetSalesBySaleIdRes{
		Status:  true,
		Message: "Sales fetched successfully",
		CustomerData: sales.CustomerNewRes{
			Id:      customerData.Id,
			Name:    customerData.FirstName + " " + customerData.LastName,
			Email:   customerData.Email,
			Address: customerData.Address,
		},
		Data: allSales,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
