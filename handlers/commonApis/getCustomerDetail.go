package commonApis

import (
	"tbvAssistant/database"
	commonApis "tbvAssistant/dto/admin/commonApis"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch customer detail
// @Description Fetch customer detail
// @Tags commonApis
// @Accept application/json
// @Param Authorization header string true "Authentication header"
// @Param customerId query string true "customerId"
// @Produce json
// @Success 200 {object} commonApis.GetCustomerDetailRes
// @Router /customerAdmin/common/get-customer-detail [get]
func FetchCustomerById(c *fiber.Ctx) error {
	customerId := c.Query("customerId", "")
	if customerId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.GetCustomerDetailRes{
			Status:  false,
			Message: "customerId is mandatory",
		})
	}

	customerObjId, err := primitive.ObjectIDFromHex(customerId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(commonApis.GetCustomerDetailRes{
			Status:  false,
			Message: "Invalid customerId format",
		})
	}

	var customerData entity.CustomerEntity
	err = database.GetCollection("customer").FindOne(ctx, bson.M{"_id": customerObjId}).Decode(&customerData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(commonApis.GetCustomerDetailRes{
				Status:  false,
				Message: "customer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetCustomerDetailRes{
			Status:  false,
			Message: "Failed to fetch customer data: " + err.Error(),
		})
	}

	salesCursor, err := database.GetCollection("sale").Find(ctx, bson.M{"customer.id": customerObjId})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetCustomerDetailRes{
			Status:  false,
			Message: "Failed to fetch sales data: " + err.Error(),
		})
	}
	defer salesCursor.Close(ctx)

	var displayDate time.Time
	displayDateSet := false
	mobileSet := map[string]bool{}
	storeUIDSet := map[primitive.ObjectID]bool{}
	var mobileNumbers []string
	for salesCursor.Next(ctx) {
		var sale entity.SalesEntity
		if err := salesCursor.Decode(&sale); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetCustomerDetailRes{
				Status:  false,
				Message: "Failed to decode sales data: " + err.Error(),
			})
		}
		if !mobileSet[sale.Number] {
			mobileNumbers = append(mobileNumbers, sale.Number)
			mobileSet[sale.Number] = true
		}

		if !displayDateSet {
			displayDate = sale.DisplayedDate
			displayDateSet = true
		}

		storeUIDSet[sale.Store.Id] = true
	}

	var storeUIDs []primitive.ObjectID
	for storeId := range storeUIDSet {
		storeUIDs = append(storeUIDs, storeId)
	}

	var stores []commonApis.Stores
	if len(storeUIDs) > 0 {
		storeFilter := bson.M{"_id": bson.M{"$in": storeUIDs}}
		storeCursor, err := database.GetCollection("store").Find(ctx, storeFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetCustomerDetailRes{
				Status:  false,
				Message: "Failed to fetch store data: " + err.Error(),
			})
		}
		defer storeCursor.Close(ctx)

		for storeCursor.Next(ctx) {
			var storeData entity.VeryNewStoreEntity
			if err := storeCursor.Decode(&storeData); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetCustomerDetailRes{
					Status:  false,
					Message: "Failed to fetch stores data: " + err.Error(),
				})
			}

			stores = append(stores, commonApis.Stores{
				Id:    storeData.Id,
				Name:  storeData.BusinessName,
				TspId: storeData.TspId,
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.GetCustomerDetailRes{
		Status:  true,
		Message: "Store data retrieved successfully",
		DataRes: commonApis.CustomerDetailRes{
			Id:            customerData.Id,
			FirstName:     customerData.FirstName,
			LastName:      customerData.LastName,
			Email:         customerData.Email,
			Address:       customerData.Address,
			MobileNumbers: mobileNumbers,
			Stores:        stores,
			DisplayDate:   displayDate,
		},
	})
}
