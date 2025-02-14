package dealer

import (
	"context"
	"math"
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
// @Produce json
// @Success 200 {object} dealer.GetDealersPaginationRes
// @Router /admin/dealers/get-all-dealers [get]
func FetchDealersWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")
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

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := userColl.Find(ctx, filter, findOptions, sortOptions)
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
			FirstName: dealerData.Dealer.FirstName,
			LastName:  dealerData.Dealer.LastName,
			Email:     email,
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

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := dealer.GetDealersPaginationRes{
		Status:  true,
		Message: "Dealers fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
