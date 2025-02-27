package storeHandlers

import (
	"context"
	"math"
	"strconv"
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
// @Produce json
// @Success 200 {object} store.GetStoresPaginationRes
// @Router /admin/stores/get-all-stores [get]
func FetchStoresWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")

	storeColl := database.GetCollection("store")
	userColl := database.GetCollection("user")

	filter := bson.M{
		"isDeleted": false,
	}

	if search != "" {
		filter["businessName"] = bson.M{"$regex": search, "$options": "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := storeColl.Find(ctx, filter, findOptions, sortOptions)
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

// package storeHandlers

// import (
// 	"context"
// 	"math"
// 	"strconv"
// 	"tbvAssistant/database"
// 	store "tbvAssistant/dto/admin/store"
// 	"tbvAssistant/entity"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// 	"go.mongodb.org/mongo-driver/mongo"
// 	"go.mongodb.org/mongo-driver/mongo/options"
// )

// var ctx = context.Background()

// // @Summary Fetch stores
// // @Description Fetch stores with pagination
// // @Tags admin
// // @Accept application/json
// //
// //	@Param Authorization header	string true	"Authentication header"
// //
// // @Param page query int false "Page number, default is 1"
// // @Param perPage query int false "Number of items per page, default is 10"
// // @Param search query string false "Search keyword for business name"
// // @Produce json
// // @Success 200 {object} store.GetStoresPaginationRes
// // @Router /admin/stores/get-all-stores [get]
// func FetchStoresWithPagination(c *fiber.Ctx) error {
// 	page, _ := strconv.Atoi(c.Query("page", "1"))
// 	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
// 	search := c.Query("search", "")

// 	storeColl := database.GetCollection("store")
// 	userColl := database.GetCollection("user")

// 	filter := bson.M{"isDeleted": false}
// 	if search != "" {
// 		filter["businessName"] = bson.M{"$regex": search, "$options": "i"}
// 	}

// 	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
// 	skip := (page - 1) * limit
// 	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

// 	cursor, err := storeColl.Find(ctx, filter, findOptions, sortOptions)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusNotFound).JSON(store.GetStoresPaginationRes{
// 				Status:  false,
// 				Message: "Store not found",
// 			})
// 		}
// 		return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
// 			Status:  false,
// 			Message: "Failed to fetch store from MongoDB: " + err.Error(),
// 		})
// 	}
// 	defer cursor.Close(ctx)

// 	stores := []entity.VeryNewStoreEntity{}
// 	if err := cursor.All(ctx, &stores); err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
// 			Status:  false,
// 			Message: "Failed to decode store data: " + err.Error(),
// 		})
// 	}

// 	// Extract user IDs
// 	userIdSet := make(map[primitive.ObjectID]struct{})
// 	for _, store := range stores {
// 		if !store.Dealer.Id.IsZero() {
// 			userIdSet[store.Dealer.Id] = struct{}{}
// 		}
// 		if !store.MasterAgent.Id.IsZero() {
// 			userIdSet[store.MasterAgent.Id] = struct{}{}
// 		}
// 	}

// 	// Fetch user details
// 	userIds := make([]primitive.ObjectID, 0, len(userIdSet))
// 	for id := range userIdSet {
// 		userIds = append(userIds, id)
// 	}

// 	userMap := make(map[primitive.ObjectID]entity.VeryUserEntity)
// 	if len(userIds) > 0 {
// 		userFilter := bson.M{"_id": bson.M{"$in": userIds}}
// 		userCursor, err := userColl.Find(ctx, userFilter)
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
// 				Status:  false,
// 				Message: "Failed to fetch user details: " + err.Error(),
// 			})
// 		}
// 		defer userCursor.Close(ctx)

// 		users := []entity.VeryUserEntity{}
// 		if err := userCursor.All(ctx, &users); err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
// 				Status:  false,
// 				Message: "Failed to decode user details: " + err.Error(),
// 			})
// 		}

// 		for _, user := range users {
// 			userMap[user.Id] = user
// 		}
// 	}

// 	// Prepare response
// 	response := store.StoresPaginationResponse{
// 		Total:       0,
// 		PerPage:     limit,
// 		CurrentPage: page,
// 		TotalPages:  0,
// 		StoresRes:   []store.GetStoresRes{},
// 	}

// 	for _, storeData := range stores {
// 		var dealerFirstName, dealerLastName string
// 		var masterAgentFirstName, masterAgentLastName string
// 		var isDealerRegistered, isMasterAgentRegistered bool

// 		if storeData.Dealer != nil && !storeData.Dealer.Id.IsZero() {
// 			if dealerDetails, ok := userMap[storeData.Dealer.Id]; ok {
// 				if dealerDetails.Dealer != nil {
// 					dealerFirstName = dealerDetails.Dealer.FirstName
// 					dealerLastName = dealerDetails.Dealer.LastName
// 				}
// 				isDealerRegistered = dealerDetails.Status.Registration.IsRegistered
// 			}
// 		}

// 		if storeData.MasterAgent != nil && !storeData.MasterAgent.Id.IsZero() {
// 			if masterAgentDetails, ok := userMap[storeData.MasterAgent.Id]; ok {
// 				if masterAgentDetails.MasterAgent != nil {
// 					masterAgentFirstName = masterAgentDetails.MasterAgent.FirstName
// 					masterAgentLastName = masterAgentDetails.MasterAgent.LastName
// 				}
// 				isMasterAgentRegistered = masterAgentDetails.Status.Registration.IsRegistered
// 			}
// 		}

// 		storeRes := store.GetStoresRes{
// 			Id:           storeData.Id,
// 			BusinessName: storeData.BusinessName,
// 			TspId:        storeData.TspId,
// 			Email:        storeData.StoreEmail,
// 			Dealer: store.Dealer{
// 				Id:           storeData.Dealer.Id,
// 				FirstName:    dealerFirstName,
// 				LastName:     dealerLastName,
// 				IsRegistered: isDealerRegistered,
// 			},
// 			MasterAgent: store.MasterAgent{
// 				Id:           storeData.MasterAgent.Id,
// 				FirstName:    masterAgentFirstName,
// 				LastName:     masterAgentLastName,
// 				IsRegistered: isMasterAgentRegistered,
// 			},
// 		}

// 		response.StoresRes = append(response.StoresRes, storeRes)
// 	}

// 	totalCount, err := storeColl.CountDocuments(ctx, filter)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(store.GetStoresPaginationRes{
// 			Status:  false,
// 			Message: "Failed to count stores: " + err.Error(),
// 		})
// 	}

// 	response.Total = int(totalCount)
// 	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

// 	finalResponse := store.GetStoresPaginationRes{
// 		Status:  true,
// 		Message: "Stores fetched successfully",
// 		Data:    response,
// 	}
// 	return c.Status(fiber.StatusOK).JSON(finalResponse)
// }
