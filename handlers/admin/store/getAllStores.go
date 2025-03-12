package storeHandlers

import (
	"context"
	"math"
	"strconv"
	"strings"
	"tbvAssistant/database"
	store "tbvAssistant/dto/admin/store"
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
// @Param businessName query string false "businessName"
// @Param dealer query string false "dealer"
// @Param email query string false "email"
// @Param tspId query string false "tspId"
// @Param masterAgent query string false "masterAgent"
// @Param sortBy query string false "sortBy"
// @Param sortOrder query string false "sortOrder"
// @Produce json
// @Success 200 {object} store.GetStoresPaginationRes
// @Router /admin/stores/get-all-stores [get]
func FetchStoresWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")
	businessName := c.Query("businessName", "")
	dealer := c.Query("dealer", "")
	email := c.Query("email", "")
	tspId := c.Query("tspId", "")
	masterAgent := c.Query("masterAgent", "")
	sortBy := c.Query("sortBy", "updatedAt")
	sortOrder := c.Query("sortOrder", "descending")

	storeColl := database.GetCollection("store")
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

	if businessName != "" {
		businessNames := strings.Split(businessName, ",")
		for _, businessName := range businessNames {
			multipleFilter = append(multipleFilter, bson.M{"businessName": businessName})
		}
	}

	if email != "" {
		emails := strings.Split(email, ",")
		for _, email := range emails {
			multipleFilter = append(multipleFilter, bson.M{"storeEmail": email})
		}
	}

	if tspId != "" {
		tspIds := strings.Split(tspId, ",")
		for _, tspId := range tspIds {
			multipleFilter = append(multipleFilter, bson.M{"tspId": tspId})
		}
	}

	if dealer != "" {
		dealerNames := strings.Split(dealer, ",")
		for _, dealer := range dealerNames {
			words := strings.Fields(dealer)
			dealerFilter := bson.M{}
			if len(words) > 0 {
				dealerFilter["dealer.firstName"] = primitive.Regex{Pattern: words[0], Options: "i"}
			}
			if len(words) > 1 {
				dealerFilter["dealer.lastName"] = primitive.Regex{Pattern: words[1], Options: "i"}
			}
			multipleFilter = append(multipleFilter, dealerFilter)
		}
	}

	if masterAgent != "" {
		masterAgentNames := strings.Split(masterAgent, ",")
		for _, masterAgent := range masterAgentNames {
			words := strings.Fields(masterAgent)
			masterAgentFilter := bson.M{}
			if len(words) > 0 {
				masterAgentFilter["masterAgent.firstName"] = words[0]
			}
			if len(words) > 1 {
				masterAgentFilter["masterAgent.lastName"] = words[1]
			}
			multipleFilter = append(multipleFilter, masterAgentFilter)
		}
	}

	sortField := "updatedAt"
	if sortBy == "businessName" {
		sortField = "businessName"
	} else if sortBy == "email" {
		sortField = "email"
	} else if sortBy == "tspId" {
		sortField = "tspId"
	} else if sortBy == "dealer" {
		sortField = "dealer.firstName"
	} else if sortBy == "masterAgent" {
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

	filter := bson.M{
		"isDeleted": false,
	}

	if search != "" {
		filter["businessName"] = bson.M{"$regex": search, "$options": "i"}
	}

	if len(multipleFilter) > 0 {
		filter["$or"] = multipleFilter
	}

	cursor, err := storeColl.Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(store.GetStoresPaginationRes{
				Status:  false,
				Message: "Store not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
			Status:  false,
			Message: "Failed to fetch store from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	stores := []entity.VeryNewStoreEntity{}
	if err := cursor.All(ctx, &stores); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
			Status:  false,
			Message: "Failed to decode store data: " + err.Error(),
		})
	}

	userIdSet := make(map[primitive.ObjectID]struct{})
	for _, store := range stores {
		userIdSet[store.Dealer.Id] = struct{}{}
		userIdSet[store.MasterAgent.Id] = struct{}{}
	}

	userIds := make([]primitive.ObjectID, 0, len(userIdSet))
	for id := range userIdSet {
		userIds = append(userIds, id)
	}

	userMap := make(map[primitive.ObjectID]entity.VeryUserEntity)
	if len(userIds) > 0 {
		userFilter := bson.M{"_id": bson.M{"$in": userIds}}
		userCursor, err := userColl.Find(ctx, userFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
				Status:  false,
				Message: "Failed to fetch user details: " + err.Error(),
			})
		}
		defer userCursor.Close(ctx)

		users := []entity.VeryUserEntity{}
		if err := userCursor.All(ctx, &users); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
				Status:  false,
				Message: "Failed to decode user details: " + err.Error(),
			})
		}

		for _, user := range users {
			userMap[user.Id] = user
		}
	}

	response := store.StoresPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		StoresRes:   []store.GetStoresRes{},
	}

	for _, storeData := range stores {
		dealerDetails := userMap[storeData.Dealer.Id]
		masterAgentDetails := userMap[storeData.MasterAgent.Id]

		dealerFirstName := ""
		dealerLastName := ""
		if dealerDetails.Dealer != nil {
			dealerFirstName = dealerDetails.Dealer.FirstName
			dealerLastName = dealerDetails.Dealer.LastName
		}

		masterAgentFirstName := ""
		masterAgentLastName := ""
		if masterAgentDetails.MasterAgent != nil {
			masterAgentFirstName = masterAgentDetails.MasterAgent.FirstName
			masterAgentLastName = masterAgentDetails.MasterAgent.LastName
		}

		storeRes := store.GetStoresRes{
			Id:           storeData.Id,
			BusinessName: storeData.BusinessName,
			TspId:        storeData.TspId,
			Email:        storeData.StoreEmail,
			Dealer: store.Dealer{
				Id:           storeData.Dealer.Id,
				FirstName:    dealerFirstName,
				LastName:     dealerLastName,
				IsRegistered: dealerDetails.Status.Registration.IsRegistered,
			},
			MasterAgent: store.MasterAgent{
				Id:           storeData.MasterAgent.Id,
				FirstName:    masterAgentFirstName,
				LastName:     masterAgentLastName,
				IsRegistered: masterAgentDetails.Status.Registration.IsRegistered,
			},
		}

		response.StoresRes = append(response.StoresRes, storeRes)
	}

	totalCount, err := storeColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
			Status:  false,
			Message: "Failed to count stores: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := store.GetStoresPaginationRes{
		Status:  true,
		Message: "Stores fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
