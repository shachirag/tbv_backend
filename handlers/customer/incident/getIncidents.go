package incidentHandlers

import (
	"math"
	"strconv"
	"tbvAssistant/database"
	incident "tbvAssistant/dto/customer/incident"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"tbvAssistant/utils/dataAccess"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch incidents
// @Description Fetch incidents
// @Tags customer
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the products for 1"
// @Param perPage query int false "Limit of products to fetch is 15"
// @Param incidentType query string false "get incidents"
// @Param storeId query string false "storeId"
// @Produce json
// @Success 200 {object} incident.GetIncidentsPaginationRes
// @Router /customer/incidents/get-incidents [get]
func FetchIncidentsWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "10"))
	storeId := c.Query("storeId", "")
	incidentType := c.Query("incidentType", "")

	middlewareData := middleware.GetMiddlewareData(c)

	if storeId == "" {
		return c.Status(fiber.StatusOK).JSON(incident.GetIncidentsPaginationRes{
			Status:  true,
			Message: "No incidents found",
			Data: incident.IncidentsPaginationResponse{
				IncidentsRes: []incident.GetIncidentsRes{},
			},
		})
	}

	var storeObjId primitive.ObjectID
	var err error
	userFilter := bson.M{
		"_id": middlewareData.Id,
	}

	var userData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, userFilter).Decode(&userData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
			Status:  false,
			Message: "Failed to fetch user: " + err.Error(),
		})
	}

	// permissions := getUserPermissions(userData.Permissions.IncidentReport)

	incidentColl := database.GetCollection("incident")

	filter := bson.M{"isDeleted": false}

	if incidentType == "myself" {
		filter["userId"] = middlewareData.Id
	}

	if storeId != "" {
		storeObjId, err = primitive.ObjectIDFromHex(storeId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "Failed to convert storeId to ObjectId",
			})
		}
		filter["storeId"] = storeObjId
	}

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(bson.M{"createdAt": -1})

	cursor, err := incidentColl.Find(ctx, filter, findOptions)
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

	incidentReportPermissions := getUserPermissions(userData.Permissions, "incidentReports")

	now := time.Now().UTC()
	for _, incidentData := range incidents {
		isEdit := incidentReportPermissions["isEdit"]
		isDelete := incidentReportPermissions["isDelete"]

		if middlewareData.Role == "storeAssociate" && incidentData.UserId != middlewareData.Id {
			isEdit = false
			isDelete = false
		}

		if middlewareData.Role != "storeAssociate" {
			duration := now.Sub(incidentData.CreatedAt)
			if isEdit {
				if hasSpecificPermission(userData.Permissions, "incidentReports", "updateOwnTsp24hr") && duration.Hours() > 24 {
					isEdit = false
				} else if hasSpecificPermission(userData.Permissions, "incidentReports", "updateOwnSub24hr") && duration.Hours() > 24 && incidentData.UserId == middlewareData.Id {
					isEdit = false
				}
			}

			if isDelete {
				if hasSpecificPermission(userData.Permissions, "incidentReports", "deleteOwnTsp24hr") && duration.Hours() > 24 {
					isDelete = false
				} else if hasSpecificPermission(userData.Permissions, "incidentReports", "deleteOwnSub24hr") && duration.Hours() > 24 && incidentData.UserId == middlewareData.Id {
					isDelete = false
				}
			}
		}

		incidentRes := incident.GetIncidentsRes{
			Id:               incidentData.Id,
			Inc:              incidentData.IncidentId,
			Date:             incidentData.CreatedAt.Format("02-01-2006T15:04:05.347+00:00"),
			Type:             incidentData.Type,
			ShortDesc:        incidentData.ShortDescription,
			LongDesc:         incidentData.LongDescription,
			Sim:              incidentData.Sim,
			Esn:              incidentData.Esn,
			IsAdd:            incidentReportPermissions["isAdd"],
			IsView:           incidentReportPermissions["isView"],
			IsDelete:         isDelete,
			IsExport:         incidentReportPermissions["isExport"],
			IsEdit:           isEdit,
			UploadMedia:      incidentData.UploadMedia,
			PasteScreenshots: incidentData.PasteScreenshots,
			Brand:            incidentData.Brand,
			Phone:            incidentData.Number,
		}

		if user, exists := userDetails[incidentData.UserId]; exists {
			var zipCode *string
			submittedBy := ""

			switch user.Role {
			case "dealer":
				zipCode = user.Dealer.PinNumber
				submittedBy = user.Dealer.FirstName + " " + user.Dealer.LastName
			case "storeManager":
				zipCode = user.StoreManager.PinNumber
				submittedBy = user.StoreManager.FirstName + " " + user.StoreManager.LastName
			case "districtManager":
				zipCode = user.DistrictManager.PinNumber
				submittedBy = user.DistrictManager.FirstName + " " + user.DistrictManager.LastName
			case "storeAssistantManager":
				zipCode = user.StoreAssistantManager.PinNumber
				submittedBy = user.StoreAssistantManager.FirstName + " " + user.StoreAssistantManager.LastName
			case "storeAssociate":
				zipCode = user.StoreAssociate.PinNumber
				submittedBy = user.StoreAssociate.FirstName + " " + user.StoreAssociate.LastName
			case "operation":
				zipCode = user.Operation.PinNumber
				submittedBy = user.Operation.FirstName + " " + user.Operation.LastName
			}

			incidentRes.ZipCode = zipCode
			incidentRes.PositionShortName = user.RoleShortName
			incidentRes.SubmittedBy = submittedBy
		}

		if store, exists := storeDetails[incidentData.StoreId]; exists {
			incidentRes.Store = incident.Store{
				Id:        store.Id,
				StoreName: store.BusinessName,
			}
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

	isExportIncidentReport := false
	if userData.Permissions != nil {
		for _, permission := range *userData.Permissions {
			if permission.Tool == "incidentReports" {
				for _, entity := range permission.Permissions {
					if entity.Tag == "export" {
						isExportIncidentReport = true
						break
					}
				}
			}
		}
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))
	response.IsExport = isExportIncidentReport

	finalResponse := incident.GetIncidentsPaginationRes{
		Status:  true,
		Message: "Incidents fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}

func getUserPermissions(userPermissions *[]entity.PermissionsData, tool string) map[string]bool {
	permissionsMap := map[string]bool{
		"isView":   false,
		"isAdd":    false,
		"isEdit":   false,
		"isDelete": false,
		// "isExport": false,
	}

	if userPermissions == nil {
		return permissionsMap
	}

	for _, permData := range *userPermissions {
		if permData.Tool == tool {
			for _, permEntity := range permData.Permissions {
				switch permEntity.Tag {
				case "view":
					permissionsMap["isView"] = true
				case "create":
					permissionsMap["isAdd"] = true
				case "update":
					permissionsMap["isEdit"] = true
				case "delete":
					permissionsMap["isDelete"] = true
					// case "export":
					// 	permissionsMap["isExport"] = true
				}

				if permEntity.SubPermissions != nil {
					for _, subPerm := range *permEntity.SubPermissions {
						switch subPerm.Tag {
						case "updateOwnTsp", "updateOwnSub", "updateOwnTsp24hr", "updateOwnSub24hr":
							permissionsMap["isEdit"] = true
						case "deleteOwnTsp", "deleteOwnSub", "deleteOwnTsp24hr", "deleteOwnSub24hr":
							permissionsMap["isDelete"] = true
						}
					}
				}
			}
			break
		}
	}
	return permissionsMap
}

func hasSpecificPermission(userPermissions *[]entity.PermissionsData, toolName string, permission string) bool {
	if userPermissions == nil {
		return false
	}

	for _, permData := range *userPermissions {
		if permData.Tool == toolName {
			for _, permEntity := range permData.Permissions {
				if permEntity.Tag == permission {
					return true
				}
				if permEntity.SubPermissions != nil {
					for _, subPerm := range *permEntity.SubPermissions {
						if subPerm.Tag == permission {
							return true
						}
					}
				}
			}
		}
	}
	return false
}
