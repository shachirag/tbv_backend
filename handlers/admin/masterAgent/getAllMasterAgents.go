package masterAgent

import (
	"context"
	"math"
	"strconv"
	"strings"
	"tbvAssistant/database"
	masterAgent "tbvAssistant/dto/admin/masterAgent"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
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
// @Param isRegistered query bool true "isRegistered"
// @Produce json
// @Success 200 {object} masterAgent.GetMasterAgentsPaginationRes
// @Router /admin/masterAgents/get-all-masterAgent [get]
func FetchMasterAgentsWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")
	// isRegistered := c.Query("isRegistered", "")
	// if isRegistered == "" {
	// 	return c.Status(fiber.StatusBadRequest).JSON(masterAgent.GetMasterAgentsPaginationRes{
	// 		Status:  false,
	// 		Message: "isRegistered parameter is mandatory",
	// 	})
	// }

	userColl := database.GetCollection("user")

	// isRegisteredBool, err := strconv.ParseBool(isRegistered)
	// if err != nil {
	// 	return c.Status(fiber.StatusBadRequest).JSON(masterAgent.GetMasterAgentsPaginationRes{
	// 		Status:  false,
	// 		Message: "Invalid isRegistered value. Expected 'true' or 'false'.",
	// 	})
	// }

	filter := bson.M{
		"role": "masterAgent",
		// "status.registration.isRegistered": isRegisteredBool,
		"status.registration.registrationRequestStatus": "accepted",
		"status.isDeleted": false,
		"status.isBlocked": false,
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
	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := userColl.Find(ctx, filter, findOptions, sortOptions)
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

	var masterAgentIDs []primitive.ObjectID
	for _, masterAgentData := range masterAgents {
		masterAgentIDs = append(masterAgentIDs, masterAgentData.Id)
	}

	storeCountMap := make(map[primitive.ObjectID]int64)
	if len(masterAgentIDs) > 0 {
		storeColl := database.GetCollection("store")
		storeFilter := bson.M{"masterAgent.id": bson.M{"$in": masterAgentIDs}, "isDeleted": false}

		storeCursor, err := storeColl.Find(ctx, storeFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(masterAgent.GetMasterAgentsPaginationRes{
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

	response := masterAgent.MasterAgentsPaginationResponse{
		Total:           0,
		PerPage:         limit,
		CurrentPage:     page,
		TotalPages:      0,
		MasterAgentsRes: []masterAgent.GetMasterAgentsRes{},
	}

	for _, masterAgentData := range masterAgents {
		storeCount := storeCountMap[masterAgentData.Id]

		// email := ""
		// if isRegisteredBool {
		// 	email = masterAgentData.Login.Email
		// } else {
		// 	email = masterAgentData.MasterAgent.ContactEmails[0]
		// }

		isAlreadyPasswordSend := false
		if masterAgentData.Login.Password != "" {
			isAlreadyPasswordSend = true
		}

		dealerRes := masterAgent.GetMasterAgentsRes{
			Id:                    masterAgentData.Id,
			FirstName:             masterAgentData.MasterAgent.FirstName,
			LastName:              masterAgentData.MasterAgent.LastName,
			Email:                 masterAgentData.Login.Email,
			IsAlreadyPasswordSend: isAlreadyPasswordSend,
			MobileNumber: masterAgent.MobileNumber{
				DialCode: masterAgentData.MasterAgent.MobileNumber.DialCode,
				Number:   masterAgentData.MasterAgent.MobileNumber.Number,
			},
			NoOfStores:   storeCount,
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

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := masterAgent.GetMasterAgentsPaginationRes{
		Status:  true,
		Message: "MasterAgents fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
