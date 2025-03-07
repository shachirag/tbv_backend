package commonApis

import (
	"context"
	"math"
	"strconv"
	"strings"
	"tbvAssistant/database"
	inbox "tbvAssistant/dto/admin/inbox"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary get all inboxes
// @Description get all inboxes
// @Tags commonApis
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param search query string false "search"
// @Produce json
// @Success 200 {object} inbox.GetInboxPaginationRes
// @Router /customerAdmin/common/get-all-inboxes [get]
func FetchAllInboxesWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")

	middlewareData := middleware.GetMiddlewareData(c)

	var userData entity.VeryUserEntity
	err := database.GetCollection("user").FindOne(ctx, bson.M{"_id": middlewareData.Id}).Decode(&userData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
			Status:  false,
			Message: "Failed to fetch user data: " + err.Error(),
		})
	}

	loginUserStoreIds := []primitive.ObjectID{}
	switch userData.Role {
	case "dealer":
		if len(userData.Dealer.Stores) > 0 {
			loginUserStoreIds = userData.Dealer.Stores
		}
	case "districtManager":
		if len(userData.DistrictManager.Stores) > 0 {
			loginUserStoreIds = userData.DistrictManager.Stores
		}
	case "storeManager":
		if len(userData.StoreManager.Stores) > 0 {
			loginUserStoreIds = userData.StoreManager.Stores
		}
	case "storeAssistantManager":
		if len(userData.StoreAssistantManager.Stores) > 0 {
			loginUserStoreIds = userData.StoreAssistantManager.Stores
		}
	case "storeAssociate":
		if len(userData.StoreAssociate.Stores) > 0 {
			loginUserStoreIds = userData.StoreAssociate.Stores
		}
	case "operation":
		if len(userData.Operation.Stores) > 0 {
			loginUserStoreIds = userData.Operation.Stores
		}
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
			Status:  false,
			Message: "invalid role",
		})
	}

	inboxColl := database.GetCollection("inbox")
	userColl := database.GetCollection("user")

	filter := bson.M{
		"status": "pending",
	}

	if middlewareData.Role == "masterAgent" {
		filter["masterAgentId"] = middlewareData.Id
	} else {
		filter["displayedOnly"] = middlewareData.Role
		if len(loginUserStoreIds) > 0 {
			filter["stores"] = bson.M{"$in": loginUserStoreIds}
		}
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
		filter["$and"] = nameConditions
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})
	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := inboxColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
			Status:  false,
			Message: "Failed to fetch inbox from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var inboxes []entity.InboxEntity
	if err := cursor.All(ctx, &inboxes); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
			Status:  false,
			Message: "Failed to decode inbox data: " + err.Error(),
		})
	}

	var userIds []primitive.ObjectID
	for _, inboxData := range inboxes {
		if inboxData.UserId != primitive.NilObjectID {
			userIds = append(userIds, inboxData.UserId)
		}
	}

	usersMap := make(map[primitive.ObjectID]entity.VeryUserEntity)
	if len(userIds) > 0 {
		userCursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": userIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
				Status:  false,
				Message: "Failed to fetch user data: " + err.Error(),
			})
		}
		defer userCursor.Close(ctx)

		var users []entity.VeryUserEntity
		if err := userCursor.All(ctx, &users); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
				Status:  false,
				Message: "Failed to decode user data: " + err.Error(),
			})
		}

		for _, user := range users {
			usersMap[user.Id] = user
		}
	}

	response := inbox.InboxPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		InboxRes:    []inbox.GetInboxRes{},
	}

	for _, inboxData := range inboxes {
		userDetails, _ := usersMap[inboxData.UserId]
		firstName := ""
		lastName := ""
		email := ""
		role := ""
		dialCode := ""
		number := ""
		switch userDetails.Role {
		case "dealer":
			firstName = userDetails.Dealer.FirstName
			lastName = userDetails.Dealer.LastName
			email = userDetails.Login.Email
			role = userDetails.Role
			dialCode = userDetails.Dealer.MobileNumber.DialCode
			number = userDetails.Dealer.MobileNumber.Number
		case "districtManager":
			firstName = userDetails.DistrictManager.FirstName
			lastName = userDetails.DistrictManager.LastName
			email = userDetails.Login.Email
			role = userDetails.Role
			dialCode = userDetails.DistrictManager.MobileNumber.DialCode
			number = userDetails.DistrictManager.MobileNumber.Number
		case "storeManager":
			firstName = userDetails.StoreManager.FirstName
			lastName = userDetails.StoreManager.LastName
			email = userDetails.Login.Email
			role = userDetails.Role
			dialCode = userDetails.StoreManager.MobileNumber.DialCode
			number = userDetails.StoreManager.MobileNumber.Number
		case "storeAssistantManager":
			firstName = userDetails.StoreAssistantManager.FirstName
			lastName = userDetails.StoreAssistantManager.LastName
			email = userDetails.Login.Email
			role = userDetails.Role
			dialCode = userDetails.StoreAssistantManager.MobileNumber.DialCode
			number = userDetails.StoreAssistantManager.MobileNumber.Number
		case "storeAssociate":
			firstName = userDetails.StoreAssociate.FirstName
			lastName = userDetails.StoreAssociate.LastName
			email = userDetails.Login.Email
			role = userDetails.Role
			dialCode = userDetails.StoreAssociate.MobileNumber.DialCode
			number = userDetails.StoreAssociate.MobileNumber.Number
		case "operation":
			firstName = userDetails.Operation.FirstName
			lastName = userDetails.Operation.LastName
			email = userDetails.Login.Email
			role = userDetails.Role
			dialCode = userDetails.Operation.MobileNumber.DialCode
			number = userDetails.Operation.MobileNumber.Number
		case "masterAgentRepresentative":
			firstName = userDetails.MasterAgentRepresentative.FirstName
			lastName = userDetails.MasterAgentRepresentative.LastName
			email = userDetails.Login.Email
			role = userDetails.Role
			dialCode = userDetails.MasterAgentRepresentative.MobileNumber.DialCode
			number = userDetails.MasterAgentRepresentative.MobileNumber.Number
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
				Status:  false,
				Message: "Invalid role",
			})
		}

		inboxRes := inbox.GetInboxRes{
			Id:        inboxData.Id,
			FirstName: firstName,
			LastName:  lastName,
			Email:     email,
			MobileNumber: inbox.MobileNumber{
				DialCode: dialCode,
				Number:   number,
			},
			Role:          role,
			DisplayedOnly: inboxData.DisplayedOnly,
		}

		response.InboxRes = append(response.InboxRes, inboxRes)
	}

	totalCount, err := inboxColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
			Status:  false,
			Message: "Failed to count inboxes: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := inbox.GetInboxPaginationRes{
		Status:  true,
		Message: "Inboxes fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
