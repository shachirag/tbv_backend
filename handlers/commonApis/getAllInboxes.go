package commonApis

import (
	"context"
	"fmt"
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
// @Param fullName query string false "fullName"
// @Param email query string false "email"
// @Param number query string false "number"
// @Param role query string false "role"
// @Param sortBy query string false "sortBy"
// @Param sortOrder query string false "sortOrder"
// @Produce json
// @Success 200 {object} inbox.GetInboxPaginationRes
// @Router /customerAdmin/common/get-all-inboxes [get]
func FetchAllInboxesWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")
	fullName := c.Query("fullName", "")
	email := c.Query("email", "")
	number := c.Query("number", "")
	role := c.Query("role", "")
	sortBy := c.Query("sortBy", "updatedAt")
	sortOrder := c.Query("sortOrder", "descending")

	middlewareData := middleware.GetMiddlewareData(c)

	var userData entity.VeryUserEntity
	err := database.GetCollection("user").FindOne(ctx, bson.M{"_id": middlewareData.Id}).Decode(&userData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
			Status:  false,
			Message: "Failed to fetch user data: " + err.Error(),
		})
	}

	inboxColl := database.GetCollection("inbox")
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
	if fullName != "" {
		fullNames := strings.Split(fullName, ",")
		for _, fullName := range fullNames {
			words := strings.Fields(fullName)
			fullNameFilter := bson.M{}
			if len(words) > 0 {
				fullNameFilter["firstName"] = words[0]
			}
			if len(words) > 1 {
				fullNameFilter["lastName"] = words[1]
			}
			multipleFilter = append(multipleFilter, fullNameFilter)
		}
	}

	if role != "" {
		roles := strings.Split(role, ",")
		for _, role := range roles {
			multipleFilter = append(multipleFilter, bson.M{"role": role})
		}
	}

	filter := bson.M{
		"status": "pending",
	}

	for _, f := range multipleFilter {
		for k, v := range f {
			filter[k] = v
		}
	}

	if middlewareData.Role == "masterAgent" {
		filter["masterAgentId"] = middlewareData.Id
	} else if middlewareData.Role == "admin" {
		filter["displayedOnly"] = middlewareData.Role
	} else {
		fmt.Println("112")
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

	sortField := "updatedAt"
	if sortBy == "email" {
		sortField = "dealer.contactEmails"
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

	cursor, err := inboxColl.Find(ctx, filter, findOptions)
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

	userFilter := bson.M{"_id": bson.M{"$in": userIds}}

	if email != "" {
		emails := strings.Split(email, ",")
		emailConditions := []bson.M{}

		for _, email := range emails {
			emailConditions = append(emailConditions, bson.M{"login.email": email})
		}

		if len(emailConditions) > 0 {
			userFilter["$or"] = emailConditions
		}
	}

	if number != "" {
		numbers := strings.Split(number, ",")
		numberConditions := []bson.M{}

		for _, number := range numbers {
			numberConditions = append(numberConditions, bson.M{
				"dealer.mobileNumber.number":                    number,
				"status.isDeleted":                              false,
				"status.isBlocked":                              false,
				"status.registration.registrationRequestStatus": "pending",
			})
			numberConditions = append(numberConditions, bson.M{
				"masterAgentRepresentative.mobileNumber.number": number,
				"status.isDeleted": false,
				"status.isBlocked": false,
				"status.registration.registrationRequestStatus": "pending",
			})
			numberConditions = append(numberConditions, bson.M{
				"districtManager.mobileNumber.number":           number,
				"status.isDeleted":                              false,
				"status.isBlocked":                              false,
				"status.registration.registrationRequestStatus": "pending",
			})
			numberConditions = append(numberConditions, bson.M{
				"storeManager.mobileNumber.number":              number,
				"status.isDeleted":                              false,
				"status.isBlocked":                              false,
				"status.registration.registrationRequestStatus": "pending",
			})
			numberConditions = append(numberConditions, bson.M{
				"storeAssistantmanager.mobileNumber.number":     number,
				"status.isDeleted":                              false,
				"status.isBlocked":                              false,
				"status.registration.registrationRequestStatus": "pending",
			})
			numberConditions = append(numberConditions, bson.M{
				"storeAssociate.mobileNumber.number":            number,
				"status.isDeleted":                              false,
				"status.isBlocked":                              false,
				"status.registration.registrationRequestStatus": "pending",
			})
			numberConditions = append(numberConditions, bson.M{
				"operation.mobileNumber.number":                 number,
				"status.isDeleted":                              false,
				"status.isBlocked":                              false,
				"status.registration.registrationRequestStatus": "pending",
			})
		}

		if len(numberConditions) > 0 {
			userFilter["$or"] = numberConditions
		}
	}

	// abc, _ := json.Marshal(userFilter)
	// fmt.Println(string(abc))

	usersMap := make(map[primitive.ObjectID]entity.VeryUserEntity)
	if len(userIds) > 0 {
		userCursor, err := userColl.Find(ctx, userFilter)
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

	totalCount, err := inboxColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(inbox.GetInboxPaginationRes{
			Status:  false,
			Message: "Failed to count inboxes: " + err.Error(),
		})
	}

	response := inbox.InboxPaginationResponse{
		Total:       int(totalCount), // Use correct count here
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  int(math.Ceil(float64(totalCount) / float64(limit))),
		InboxRes:    []inbox.GetInboxRes{},
	}

	validEntries := 0
	for _, inboxData := range inboxes {
		userDetails, exists := usersMap[inboxData.UserId]
		if !exists {
			continue
		}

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
			continue // Invalid role, skip this user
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
		validEntries++
	}

	// Update total count with valid entries after filtering
	response.Total = validEntries
	response.TotalPages = int(math.Ceil(float64(validEntries) / float64(response.PerPage)))

	finalResponse := inbox.GetInboxPaginationRes{
		Status:  true,
		Message: "Inboxes fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
