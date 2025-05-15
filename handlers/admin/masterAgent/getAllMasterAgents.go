package masterAgent

import (
	"context"
	"math"
	"sort"
	"strconv"
	"strings"
	"tbvAssistant/database"
	masterAgent "tbvAssistant/dto/admin/masterAgent"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Fetch masterAgents
// @Description Fetch masterAgents
// @Tags admin
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param search query string false "search"
// @Param fullName query string false "fullName"
// @Param number query string false "number"
// @Param email query string false "email"
// @Param noOfStores query string false "noOfStores"
// @Param sortBy query string false "sortBy"
// @Param sortOrder query string false "sortOrder"
// @Produce json
// @Success 200 {object} masterAgent.GetMasterAgentsPaginationRes
// @Router /admin/masterAgents/get-all-masterAgents [get]
func FetchMasterAgentsWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")
	fullName := c.Query("fullName", "")
	email := c.Query("email", "")
	number := c.Query("number", "")
	noOfStores := c.Query("noOfStores", "")
	sortBy := c.Query("sortBy", "updatedAt")
	sortOrder := c.Query("sortOrder", "descending")

	userColl := database.GetCollection("user")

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
			multipleFilter = append(multipleFilter, bson.M{"login.email": bson.M{"$in": emailValues}})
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
			multipleFilter = append(multipleFilter, bson.M{"masterAgent.mobileNumber.number": bson.M{"$in": numberValues}})
		}
	}

	if fullName != "" {
		fullNames := strings.Split(fullName, ",")
		for _, fullName := range fullNames {
			words := strings.Fields(fullName)
			fullNameFilter := bson.M{}
			if len(words) > 0 {
				fullNameFilter["masterAgent.firstName"] = words[0]
			}
			if len(words) > 1 {
				fullNameFilter["masterAgent.lastName"] = words[1]
			}
			multipleFilter = append(multipleFilter, fullNameFilter)
		}
	}

	filter := bson.M{
		"role": "masterAgent",
		// "status.registration.isRegistered": isRegisteredBool,
		"status.registration.registrationRequestStatus": "accepted",
		"status.isDeleted": false,
		"status.isBlocked": false,
	}

	for _, f := range multipleFilter {
		for k, v := range f {
			filter[k] = v
		}
	}

	if search != "" {
		words := strings.Fields(search)

		var nameConditions []bson.M
		for _, word := range words {
			nameConditions = append(nameConditions, bson.M{
				"$or": []bson.M{
					{"masterAgent.firstName": bson.M{"$regex": word, "$options": "i"}},
					{"masterAgent.lastName": bson.M{"$regex": word, "$options": "i"}},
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
				storeFilters = append(storeFilters, bson.M{"masterAgent.stores": bson.M{"$size": count}})
			}
		}
		if len(storeFilters) > 0 {
			filter["$or"] = storeFilters
		}
	}

	sortField := "updatedAt"
	if sortBy == "email" {
		sortField = "login.email"
	} else if sortBy == "number" {
		sortField = "masterAgent.mobileNumber.number"
	} else if sortBy == "fullName" {
		sortField = "masterAgent.firstName"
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
			return c.Status(fiber.StatusNotFound).JSON(masterAgent.GetMasterAgentsPaginationRes{
				Status:  false,
				Message: "masterAgent not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.GetMasterAgentsPaginationRes{
			Status:  false,
			Message: "Failed to fetch masterAgent from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	masterAgents := []entity.VeryUserEntity{}
	if err := cursor.All(ctx, &masterAgents); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.GetMasterAgentsPaginationRes{
			Status:  false,
			Message: "Failed to decode masterAgents data: " + err.Error(),
		})
	}

	response := masterAgent.MasterAgentsPaginationResponse{
		Total:           0,
		PerPage:         limit,
		CurrentPage:     page,
		TotalPages:      0,
		MasterAgentsRes: []masterAgent.GetMasterAgentsRes{},
	}

	for _, masterAgentData := range masterAgents {

		isAlreadyPasswordSend := false
		if masterAgentData.Login.Password != "" {
			isAlreadyPasswordSend = true
		}

		var storesCount int64
		if masterAgentData.MasterAgent != nil {
			storesCount = int64(len(masterAgentData.MasterAgent.Stores))
		}

		dealerRes := masterAgent.GetMasterAgentsRes{
			Id:                    masterAgentData.Id,
			FirstName:             masterAgentData.MasterAgent.FirstName + " " + masterAgentData.MasterAgent.LastName,
			LastName:              masterAgentData.MasterAgent.LastName,
			Email:                 masterAgentData.Login.Email,
			IsAlreadyPasswordSend: isAlreadyPasswordSend,
			MobileNumber: masterAgent.MobileNumber{
				DialCode: masterAgentData.MasterAgent.MobileNumber.DialCode,
				Number:   masterAgentData.MasterAgent.MobileNumber.Number,
			},
			NoOfStores:   storesCount,
			IsRegistered: masterAgentData.Status.Registration.IsRegistered,
		}

		response.MasterAgentsRes = append(response.MasterAgentsRes, dealerRes)
	}

	totalCount, err := userColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.GetMasterAgentsPaginationRes{
			Status:  false,
			Message: "Failed to count masterAgents: " + err.Error(),
		})
	}

	if sortBy == "noOfStores" {
		sort.Slice(response.MasterAgentsRes, func(i, j int) bool {
			if sortDirection == 1 {
				return response.MasterAgentsRes[i].NoOfStores < response.MasterAgentsRes[j].NoOfStores
			}
			return response.MasterAgentsRes[i].NoOfStores > response.MasterAgentsRes[j].NoOfStores
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := masterAgent.GetMasterAgentsPaginationRes{
		Status:  true,
		Message: "MasterAgents fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
