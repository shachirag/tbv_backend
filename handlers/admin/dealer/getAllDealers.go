package dealer

import (
	"context"
	"math"
	"sort"
	"strconv"
	"strings"
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Fetch incidents
// @Description Fetch incidents
// @Tags admin
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param search query string false "search"
// @Param isRegistered query bool true "isRegistered"
// @Param fullName query string false "fullName"
// @Param number query string false "number"
// @Param email query string false "email"
// @Param noOfStores query string false "noOfStores"
// @Param sortBy query string false "sortBy"
// @Param sortOrder query string false "sortOrder"
// @Produce json
// @Success 200 {object} dealer.GetDealersPaginationRes
// @Router /admin/dealers/get-all-dealers [get]
func FetchDealersWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")
	fullName := c.Query("fullName", "")
	email := c.Query("email", "")
	number := c.Query("number", "")
	noOfStores := c.Query("noOfStores", "")
	sortBy := c.Query("sortBy", "updatedAt")
	sortOrder := c.Query("sortOrder", "descending")

	isRegistered := c.Query("isRegistered", "")
	if isRegistered == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.GetDealersPaginationRes{
			Status:  false,
			Message: "isRegistered parameter is mandatory",
		})
	}

	userColl := database.GetCollection("user")

	isRegisteredBool, err := strconv.ParseBool(isRegistered)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dealer.GetDealersPaginationRes{
			Status:  false,
			Message: "Invalid isRegistered value. Expected 'true' or 'false'.",
		})
	}

	var sortDirection int
	if sortOrder == "ascending" {
		sortDirection = 1
	} else if sortOrder == "descending" {
		sortDirection = -1
	} else {
		sortDirection = -1
	}

	multipleFilter := []bson.M{}

	if email != "" {
		emails := strings.Split(email, ",")
		var emailValues []string
		for _, e := range emails {
			e = strings.TrimSpace(e)
			if e != "" {
				emailValues = append(emailValues, e)
			}
		}
		if len(emailValues) > 0 {
			if isRegisteredBool {
				multipleFilter = append(multipleFilter, bson.M{"login.email": bson.M{"$in": emailValues}})
			} else {
				multipleFilter = append(multipleFilter, bson.M{"dealer.contactEmails.0": bson.M{"$in": emailValues}})
			}
		}
	}

	if number != "" {
		numbers := strings.Split(number, ",")
		var numberValues []string
		for _, n := range numbers {
			n = strings.TrimSpace(n)
			if n != "" {
				numberValues = append(numberValues, n)
			}
		}
		if len(numberValues) > 0 {
			if isRegisteredBool {
				multipleFilter = append(multipleFilter, bson.M{"dealer.mobileNumber.number": bson.M{"$in": numberValues}})
			} else {
				multipleFilter = append(multipleFilter, bson.M{"dealer.contactNumbers.0": bson.M{"$in": numberValues}})
			}
		}
	}

	if fullName != "" {
		fullNames := strings.Split(fullName, ",")
		for _, fullName := range fullNames {
			words := strings.Fields(fullName)
			fullNameFilter := bson.M{}
			if len(words) > 0 {
				fullNameFilter["dealer.firstName"] = primitive.Regex{Pattern: words[0], Options: "i"}
			}
			if len(words) > 1 {
				fullNameFilter["dealer.lastName"] = primitive.Regex{Pattern: words[1], Options: "i"}
			}
			multipleFilter = append(multipleFilter, fullNameFilter)
		}
	}

	filter := bson.M{
		"role":                             "dealer",
		"status.registration.isRegistered": isRegisteredBool,
		"status.isDeleted":                 false,
		"status.isBlocked":                 false,
	}

	if search != "" {
		words := strings.Fields(search)
		var nameConditions []bson.M
		for _, word := range words {
			nameConditions = append(nameConditions, bson.M{
				"$or": []bson.M{
					{"dealer.firstName": bson.M{"$regex": word, "$options": "i"}},
					{"dealer.lastName": bson.M{"$regex": word, "$options": "i"}},
				},
			})
		}

		filter["$and"] = nameConditions
	}

	if noOfStores != "" {
		storeCounts := strings.Split(noOfStores, ",")
		var storeFilters []bson.M
		for _, countStr := range storeCounts {
			count, err := strconv.Atoi(countStr)
			if err == nil {
				storeFilters = append(storeFilters, bson.M{"dealer.stores": bson.M{"$size": count}})
			}
		}
		if len(storeFilters) > 0 {
			filter["$or"] = storeFilters
		}
	}

	for _, f := range multipleFilter {
		for k, v := range f {
			filter[k] = v
		}
	}

	sortField := "updatedAt"
	if sortBy == "email" {
		if isRegisteredBool {
			sortField = "login.email"
		} else {
			sortField = "dealer.contactEmails.0"
		}
	} else if sortBy == "number" {
		sortField = "dealer.mobileNumber.number"
	} else if sortBy == "fullName" {
		sortField = "dealer.firstName"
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

	cursor, err := userColl.Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(dealer.GetDealersPaginationRes{
				Status:  false,
				Message: "Dealer not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDealersPaginationRes{
			Status:  false,
			Message: "Failed to fetch dealer from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	dealers := []entity.VeryUserEntity{}
	if err := cursor.All(ctx, &dealers); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDealersPaginationRes{
			Status:  false,
			Message: "Failed to decode dealers data: " + err.Error(),
		})
	}

	var dealerIDs []primitive.ObjectID
	for _, dealerData := range dealers {
		dealerIDs = append(dealerIDs, dealerData.Id)
	}

	storeCountMap := make(map[primitive.ObjectID]int64)
	if len(dealerIDs) > 0 {
		storeColl := database.GetCollection("store")
		storeFilter := bson.M{"dealer.id": bson.M{"$in": dealerIDs}, "isDeleted": false}

		storeCursor, err := storeColl.Find(ctx, storeFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDealersPaginationRes{
				Status:  false,
				Message: "Failed to fetch store count: " + err.Error(),
			})
		}
		defer storeCursor.Close(ctx)

		for storeCursor.Next(ctx) {
			var store entity.VeryNewStoreEntity
			if err := storeCursor.Decode(&store); err == nil {
				storeCountMap[store.Dealer.Id]++
			}
		}
	}

	response := dealer.DealersPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		DealersRes:  []dealer.GetDealersRes{},
	}

	for _, dealerData := range dealers {
		storeCount := storeCountMap[dealerData.Id]

		email := ""
		if isRegisteredBool {
			email = dealerData.Login.Email
		} else {
			email = dealerData.Dealer.ContactEmails[0]
		}

		dealerRes := dealer.GetDealersRes{
			Id:        dealerData.Id,
			FirstName: dealerData.Dealer.FirstName + " " + dealerData.Dealer.LastName,
			LastName:  dealerData.Dealer.LastName,
			Email:     email,
			Din:       dealerData.Din,
			MobileNumber: dealer.MobileNumber{
				DialCode: dealerData.Dealer.MobileNumber.DialCode,
				Number:   dealerData.Dealer.MobileNumber.Number,
			},
			NoOfStores:   storeCount,
			IsRegistered: dealerData.Status.Registration.IsRegistered,
		}

		response.DealersRes = append(response.DealersRes, dealerRes)
	}

	totalCount, err := userColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDealersPaginationRes{
			Status:  false,
			Message: "Failed to count dealers: " + err.Error(),
		})
	}

	if sortBy == "noOfStores" {
		sort.Slice(response.DealersRes, func(i, j int) bool {
			if sortDirection == 1 {
				return response.DealersRes[i].NoOfStores < response.DealersRes[j].NoOfStores
			}
			return response.DealersRes[i].NoOfStores > response.DealersRes[j].NoOfStores
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := dealer.GetDealersPaginationRes{
		Status:  true,
		Message: "Dealers fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
