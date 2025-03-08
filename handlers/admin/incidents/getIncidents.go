package incidentsHandlers

import (
	"context"
	"math"
	"strconv"
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"tbvAssistant/utils/dataAccess"
	"time"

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
// @Param type query string false "type"
// @Param search query string false "search"
// @Param role query string false "role"
// @Param brand query string false "brand"
// @Param zipCode query string false "zipCode"
// @Param fromDate query string false "Filter vacation experts by fromDate (in DD-MM-YYYY format)"
// @Param toDate query string false "Filter vacation experts by toDate (in DD-MM-YYYY format)"
// @Produce json
// @Success 200 {object} incident.GetIncidentsPaginationRes
// @Router /admin/incidents/get-incidents [get]
func FetchAdminIncidentsWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	search := c.Query("search", "")
	role := c.Query("role", "")
	brand := c.Query("brand", "")
	incidentType := c.Query("type", "")
	zipCode := c.Query("zipCode", "")
	fromDateStr := c.Query("fromDate", "")
	toDateStr := c.Query("toDate", "")

	var fromDate, toDate time.Time
	var err error
	if fromDateStr != "" {
		fromDate, err = utils.ParseDate(fromDateStr)
		if err != nil {
			return c.Status(400).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "fromDate must be of type DD-MM-YYYY",
			})
		}
	}

	if toDateStr != "" {
		toDate, err = utils.ParseDate(toDateStr)
		if err != nil {
			return c.Status(400).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "toDate must be of type DD-MM-YYYY",
			})
		}
	}

	incidentColl := database.GetCollection("incident")
	userColl := database.GetCollection("user")

	filter := bson.M{"isDeleted": false}
	if search != "" {
		filter["incidentId"] = bson.M{"$regex": search, "$options": "i"}
	}

	if brand != "" {
		filter["brand"] = brand
	}

	if incidentType != "" {
		filter["type"] = incidentType
	}

	if !fromDate.IsZero() && !toDate.IsZero() {
		toDate = toDate.Add(24*time.Hour - time.Nanosecond)
		filter["createdAt"] = bson.M{
			"$gte": fromDate,
			"$lte": toDate,
		}
	} else {
		if !fromDate.IsZero() {
			filter["createdAt"] = bson.M{
				"$gte": fromDate,
			}
		}

		if !toDate.IsZero() {
			toDate = toDate.Add(24*time.Hour - time.Nanosecond)
			filter["createdAt"] = bson.M{
				"$lte": toDate,
			}
		}
	}

	userFilter := bson.M{}
	if role != "" {
		userFilter["role"] = role
	}

	if zipCode != "" {
		userFilter["$or"] = []bson.M{
			{"dealer.address.zipCode": bson.M{"$regex": zipCode, "$options": "i"}},
			{"districtManager.address.zipCode": bson.M{"$regex": zipCode, "$options": "i"}},
			{"storeManager.address.zipCode": bson.M{"$regex": zipCode, "$options": "i"}},
			{"storeAssistantManager.address.zipCode": bson.M{"$regex": zipCode, "$options": "i"}},
			{"storeAssociate.address.zipCode": bson.M{"$regex": zipCode, "$options": "i"}},
			{"operation.address.zipCode": bson.M{"$regex": zipCode, "$options": "i"}},
		}
	}

	var customerIds []primitive.ObjectID
	if len(userFilter) > 0 {
		cursor, err := userColl.Find(ctx, userFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Failed to fetch users from MongoDB: " + err.Error(),
			})
		}
		defer cursor.Close(ctx)

		for cursor.Next(ctx) {
			var user entity.VeryUserEntity
			if err := cursor.Decode(&user); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
					Status:  false,
					Message: "Failed to decode user data: " + err.Error(),
				})
			}
			customerIds = append(customerIds, user.Id)
		}

		if err := cursor.Err(); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Error occurred during user cursor iteration: " + err.Error(),
			})
		}
	}

	if len(userFilter) > 0 && len(customerIds) == 0 {
		return c.Status(fiber.StatusOK).JSON(incident.GetIncidentsPaginationRes{
			Status:  true,
			Message: "No incidents found",
			Data: incident.IncidentsPaginationResponse{
				Total:        0,
				PerPage:      limit,
				CurrentPage:  page,
				TotalPages:   0,
				IncidentsRes: []incident.GetIncidentsRes{},
			},
		})
	}

	if len(customerIds) > 0 {
		filter["userId"] = bson.M{"$in": customerIds}
	}

	sortOptions := options.Find().SetSort(bson.M{"createdAt": -1})

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(bson.M{"createdAt": -1})

	cursor, err := incidentColl.Find(ctx, filter, findOptions, sortOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "No incidents found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
			Status:  false,
			Message: "Failed to fetch incidents: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := incident.IncidentsPaginationResponse{
		Total:        0,
		PerPage:      limit,
		CurrentPage:  page,
		TotalPages:   0,
		IncidentsRes: []incident.GetIncidentsRes{},
	}

	userIds := []primitive.ObjectID{}
	storeIds := []primitive.ObjectID{}
	incidents := []entity.IncidentEntity{}

	for cursor.Next(ctx) {
		var incidentData entity.IncidentEntity
		if err := cursor.Decode(&incidentData); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Failed to decode incident data: " + err.Error(),
			})
		}

		userIds = append(userIds, incidentData.UserId)
		if incidentData.StoreId != primitive.NilObjectID {
			storeIds = append(storeIds, incidentData.StoreId)
		}

		incidents = append(incidents, incidentData)
	}

	// Fetch User Details
	userDetails := make(map[primitive.ObjectID]entity.VeryUserEntity)
	if len(userIds) > 0 {
		userDetails, err = dataAccess.FetchUserDetails(userIds)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Failed to fetch user details: " + err.Error(),
			})
		}
	}

	// Fetch Store Details
	storeDetails := make(map[primitive.ObjectID]entity.VeryNewStoreEntity)
	if len(storeIds) > 0 {
		storeColl := database.GetCollection("store")
		storeCursor, err := storeColl.Find(ctx, bson.M{"_id": bson.M{"$in": storeIds}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Failed to fetch store details: " + err.Error(),
			})
		}
		defer storeCursor.Close(ctx)

		for storeCursor.Next(ctx) {
			var store entity.VeryNewStoreEntity
			if err := storeCursor.Decode(&store); err == nil {
				storeDetails[store.Id] = store
			}
		}
	}

	for _, incidentData := range incidents {
		incidentRes := incident.GetIncidentsRes{
			Id:               incidentData.Id,
			Inc:              incidentData.IncidentId,
			Date:             incidentData.CreatedAt.Format("02-01-2006T15:04:05.347+00:00"),
			Type:             incidentData.Type,
			ShortDesc:        incidentData.ShortDescription,
			LongDesc:         incidentData.LongDescription,
			Sim:              incidentData.Sim,
			Esn:              incidentData.Esn,
			UploadMedia:      incidentData.UploadMedia,
			PasteScreenshots: incidentData.PasteScreenshots,
			Brand:            incidentData.Brand,
			Phone:            incidentData.Number,
		}

		if user, exists := userDetails[incidentData.UserId]; exists {
			var zipCode *string
			submittedBy := ""
			firstName := ""
			lastName := ""
			email := ""
			image := ""
			role := ""

			switch user.Role {
			case "dealer":
				zipCode = user.Dealer.PinNumber
				firstName = user.Dealer.FirstName
				lastName = user.Dealer.LastName
				email = user.Login.Email
				image = user.Dealer.Image
				role = user.Role
				submittedBy = user.Dealer.FirstName + " " + user.Dealer.LastName
			case "storeManager":
				zipCode = user.StoreManager.PinNumber
				firstName = user.StoreManager.FirstName
				lastName = user.StoreManager.LastName
				email = user.Login.Email
				image = user.StoreManager.Image
				role = user.Role
				submittedBy = user.StoreManager.FirstName + " " + user.StoreManager.LastName
			case "districtManager":
				firstName = user.DistrictManager.FirstName
				lastName = user.DistrictManager.LastName
				email = user.Login.Email
				image = user.DistrictManager.Image
				role = user.Role
				zipCode = user.DistrictManager.PinNumber
				submittedBy = user.DistrictManager.FirstName + " " + user.DistrictManager.LastName
			case "storeAssistantManager":
				firstName = user.StoreAssistantManager.FirstName
				lastName = user.StoreAssistantManager.LastName
				email = user.Login.Email
				image = user.StoreAssistantManager.Image
				role = user.Role
				zipCode = user.StoreAssistantManager.PinNumber
				submittedBy = user.StoreAssistantManager.FirstName + " " + user.StoreAssistantManager.LastName
			case "storeAssociate":
				firstName = user.StoreAssociate.FirstName
				lastName = user.StoreAssociate.LastName
				email = user.Login.Email
				image = user.StoreAssociate.Image
				role = user.Role
				zipCode = user.StoreAssociate.PinNumber
				submittedBy = user.StoreAssociate.FirstName + " " + user.StoreAssociate.LastName
			case "operation":
				firstName = user.Operation.FirstName
				lastName = user.Operation.LastName
				email = user.Login.Email
				image = user.Operation.Image
				role = user.Role
				zipCode = user.Operation.PinNumber
				submittedBy = user.Operation.FirstName + " " + user.Operation.LastName
			default:
				return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
					Status:  false,
					Message: "Invalid Role",
				})
			}

			incidentRes.ZipCode = zipCode
			incidentRes.SubmittedBy = submittedBy
			incidentRes.User = incident.UserDetails{
				Id:        user.Id,
				FirstName: firstName,
				LastName:  lastName,
				Email:     email,
				ZipCode:   zipCode,
				Image:     image,
				Position:  &role,
			}
		}

		if store, exists := storeDetails[incidentData.StoreId]; exists {
			incidentRes.StoreId = store.Id
			incidentRes.StoreName = &store.BusinessName
		}

		response.IncidentsRes = append(response.IncidentsRes, incidentRes)
	}

	totalCount, err := incidentColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
			Status:  false,
			Message: "Failed to count incidents: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := incident.GetIncidentsPaginationRes{
		Status:  true,
		Message: "Incidents fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}
