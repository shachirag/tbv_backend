package commonApis

import (
	"tbvAssistant/database"
	inbox "tbvAssistant/dto/admin/inbox"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type GetInboxsCustomResponse struct {
	Inboxs []InboxsResponse `json:"response,omitempty"`
}

type InboxsResponse struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// @Summary Fetch Inbox
// @Description Fetch Inbox
// @Tags admin
// @Accept application/json
//
// @Param Authorization header string true "Authentication header"
// @Param type query string false "type (e.g., storeName, plan, carrier, etc.)"
// @Produce json
// @Success 200 {object} sales.GetSalesPaginationRes
// @Router /customerAdmin/common/get-inbox-keys [get]
func GetAllInboxWithCustomResponse(c *fiber.Ctx) error {
	typeParam := c.Query("type", "")

	middlewareData := middleware.GetMiddlewareData(c)

	var userData entity.VeryUserEntity
	err := database.GetCollection("user").FindOne(ctx, bson.M{"_id": middlewareData.Id}).Decode(&userData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "failed to get login user",
		})
	}

	inboxColl := database.GetCollection("inbox")
	userColl := database.GetCollection("user")

	filter := bson.M{"status": "pending"}

	if middlewareData.Role == "masterAgent" {
		filter["masterAgentId"] = middlewareData.Id
	} else if middlewareData.Role == "admin" {
		filter["displayedOnly"] = middlewareData.Role
	} else {
		var loginUserStoreIds []primitive.ObjectID
		switch userData.Role {
		case "dealer":
			loginUserStoreIds = userData.Dealer.Stores
		case "districtManager":
			loginUserStoreIds = userData.DistrictManager.Stores
		case "storeManager":
			loginUserStoreIds = userData.StoreManager.Stores
		case "storeAssistantManager":
			loginUserStoreIds = userData.StoreAssistantManager.Stores
		case "storeAssociate":
			loginUserStoreIds = userData.StoreAssociate.Stores
		case "operation":
			loginUserStoreIds = userData.Operation.Stores
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
				Status:  false,
				Message: "invalid role",
			})
		}

		filter["displayedOnly"] = middlewareData.Role
		if len(loginUserStoreIds) > 0 {
			filter["stores"] = bson.M{"$in": loginUserStoreIds}
		}
	}

	findOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := inboxColl.Find(ctx, filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  false,
				"message": "No Inbox data found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch Inbox from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	role := make(map[string]struct{})
	emailMap := make(map[string]string)
	numberMap := make(map[string]string)
	fullName := make(map[string]struct{})
	userIds := []primitive.ObjectID{}

	for cursor.Next(ctx) {
		var inboxData entity.InboxEntity
		err := cursor.Decode(&inboxData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  false,
				"message": "Failed to decode inbox data: " + err.Error(),
			})
		}

		role[inboxData.Role] = struct{}{}
		fullName[inboxData.FirstName+" "+inboxData.LastName] = struct{}{}

		userIds = append(userIds, inboxData.UserId)
	}

	if len(userIds) > 0 {
		userCursor, err := userColl.Find(ctx, bson.M{"_id": bson.M{"$in": userIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  false,
				"message": "Failed to fetch users from MongoDB: " + err.Error(),
			})
		}
		defer userCursor.Close(ctx)

		for userCursor.Next(ctx) {
			var user entity.VeryUserEntity
			if err := userCursor.Decode(&user); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"status":  false,
					"message": "Failed to decode user data: " + err.Error(),
				})
			}
			emailMap[user.Id.Hex()] = user.Login.Email
			number := ""
			switch user.Role {
			case "dealer":
				number = user.Dealer.MobileNumber.Number
			case "masterAgentRepresentative":
				number = user.MasterAgentRepresentative.MobileNumber.Number
			case "districtManager":
				number = user.DistrictManager.MobileNumber.Number
			case "storeManager":
				number = user.StoreManager.MobileNumber.Number
			case "storeAssistantManager":
				number = user.StoreAssistantManager.MobileNumber.Number
			case "storeAssociate":
				number = user.StoreAssociate.MobileNumber.Number
			case "operation":
				number = user.Operation.MobileNumber.Number
			default:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"status":  false,
					"message": "invalid role",
				})
			}
			numberMap[user.Id.Hex()] = number
		}
	}

	customResponse := GetInboxsCustomResponse{}

	switch typeParam {
	case "email":
		for _, email := range emailMap {
			customResponse.Inboxs = append(customResponse.Inboxs, InboxsResponse{Name: email})
		}
	case "number":
		for _, number := range numberMap {
			customResponse.Inboxs = append(customResponse.Inboxs, InboxsResponse{Name: number})
		}
	case "fullName":
		for name := range fullName {
			customResponse.Inboxs = append(customResponse.Inboxs, InboxsResponse{Name: name})
		}
	case "noOfStores":
		for role := range role {
			customResponse.Inboxs = append(customResponse.Inboxs, InboxsResponse{Name: role})
		}
	}

	if len(customResponse.Inboxs) == 0 {
		customResponse.Inboxs = []InboxsResponse{}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "All data",
		"data":    customResponse,
	})
}
