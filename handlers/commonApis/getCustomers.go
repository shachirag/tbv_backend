package commonApis

import (
	"math"
	"strconv"
	"strings"
	"tbvAssistant/database"
	commonApis "tbvAssistant/dto/admin/commonApis"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary get customers
// @Description get customers
// @Tags commonApis
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param search query string false "search"
// @Produce json
// @Success 200 {object} commonApis.GetCustomersPaginationRes
// @Router /customerAdmin/common/get-all-customers [get]
func FetchAllCustomersWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))
	search := c.Query("search", "")
	storeId := c.Query("storeId", "")

	filter := bson.M{}
	if storeId != "" {
		storeObjId, err := primitive.ObjectIDFromHex(storeId)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(commonApis.GetCustomersPaginationRes{
				Status:  false,
				Message: "failed to convert objectId",
			})
		}
		filter["storeId"] = storeObjId
	}

	if search != "" {
		words := strings.Fields(search)
		var nameConditions []bson.M

		for _, word := range words {
			nameConditions = append(nameConditions, bson.M{
				"$or": []bson.M{
					{"firstName": bson.M{"$regex": word, "$options": "i"}},
					{"lastName": bson.M{"$regex": word, "$options": "i"}},
				},
			})
		}

		// Search in sale.number and get matching customer IDs
		saleFilter := bson.M{
			"number": bson.M{"$regex": search, "$options": "i"},
		}
		saleCursor, err := database.GetCollection("sale").Find(ctx, saleFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetCustomersPaginationRes{
				Status:  false,
				Message: "Failed to search sales by number: " + err.Error(),
			})
		}
		defer saleCursor.Close(ctx)

		var matchedCustomerIDs []primitive.ObjectID
		for saleCursor.Next(ctx) {
			var sale entity.SalesEntity
			if err := saleCursor.Decode(&sale); err == nil {
				matchedCustomerIDs = append(matchedCustomerIDs, sale.Customer.Id)
			}
		}

		orFilter := []bson.M{
			{"$and": nameConditions},
		}

		if len(matchedCustomerIDs) > 0 {
			orFilter = append(orFilter, bson.M{
				"_id": bson.M{"$in": matchedCustomerIDs},
			})
		}

		filter["$or"] = orFilter
	}

	sortOptions := bson.D{{Key: "updatedAt", Value: -1}}

	findOptions := options.Find()
	findOptions.SetSort(sortOptions)
	findOptions.SetSkip(int64((page - 1) * limit))
	findOptions.SetLimit(int64(limit))
	findOptions.SetCollation(&options.Collation{
		Locale:   "en",
		Strength: 2,
	})

	cursor, err := database.GetCollection("customer").Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(commonApis.GetCustomersPaginationRes{
				Status:  false,
				Message: "customer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetCustomersPaginationRes{
			Status:  false,
			Message: "Failed to fetch customer from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var customers []entity.CustomerEntity
	customerIDs := []primitive.ObjectID{}
	for cursor.Next(ctx) {
		var customer entity.CustomerEntity
		if err := cursor.Decode(&customer); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetCustomersPaginationRes{
				Status:  false,
				Message: "Failed to decode customer data: " + err.Error(),
			})
		}
		customers = append(customers, customer)
		customerIDs = append(customerIDs, customer.Id)
	}

	firstSalesMap := make(map[primitive.ObjectID]entity.SalesEntity)
	if len(customerIDs) > 0 {
		salesCursor, err := database.GetCollection("sale").Find(ctx, bson.M{
			"customer.id": bson.M{"$in": customerIDs},
		}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}}))
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetCustomersPaginationRes{
				Status:  false,
				Message: "Failed to fetch sales: " + err.Error(),
			})
		}
		defer salesCursor.Close(ctx)

		for salesCursor.Next(ctx) {
			var sale entity.SalesEntity
			if err := salesCursor.Decode(&sale); err == nil {
				if _, exists := firstSalesMap[sale.Customer.Id]; !exists {
					firstSalesMap[sale.Customer.Id] = sale
				}
			}
		}
	}

	response := commonApis.CustomersPaginationResponse{
		Total:        0,
		PerPage:      limit,
		CurrentPage:  page,
		TotalPages:   0,
		CustomersRes: []commonApis.GetCustomersRes{},
	}

	for _, customer := range customers {
		sale := firstSalesMap[customer.Id]
		customerRes := commonApis.GetCustomersRes{
			Id:           customer.Id,
			FirstName:    customer.FirstName,
			LastName:     customer.LastName,
			Email:        customer.Email,
			MobileNumber: sale.Number,
			DisplayDate:  sale.DisplayedDate,
		}

		response.CustomersRes = append(response.CustomersRes, customerRes)
	}

	totalCount, err := database.GetCollection("customer").CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.GetCustomersPaginationRes{
			Status:  false,
			Message: "Failed to count customers: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := commonApis.GetCustomersPaginationRes{
		Status:  true,
		Message: "customers fetched data",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
