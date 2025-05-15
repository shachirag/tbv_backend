package sales

import (
	"math"
	"strconv"
	"strings"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"time"

	"slices"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Fetch sales
// @Description Fetch sales with filters, sorting, and pagination
// @Tags customer
// @Accept application/json
//
// @Param Authorization header string true "Authentication header"
// @Param page query int false "Page number to fetch, default is 1"
// @Param perPage query int false "Number of records per page, default is 15"
// @Param sortBy query string false "Field to sort by (e.g., 'createdAt', 'storeName', etc.), default is 'createdAt'"
// @Param sortOrder query string false "Sort order ('ascending' or 'descending'), default is 'ascending'"
// @Param storeId query string false "get by storeId"
// @Param storeName query string false "Filter by store name (case insensitive), can include multiple values separated by commas"
// @Param number query string false "Filter by number, can include multiple values separated by commas"
// @Param vpOrderNumber query string false "Filter by VP order number, can include multiple values separated by commas"
// @Param repName query string false "Filter by representative name, can include multiple values separated by commas"
// @Param modelSku query string false "Filter by model SKU common name, can include multiple values separated by commas"
// @Param imei query string false "Filter by IMEI, can include multiple values separated by commas"
// @Param planValue query string false "Filter by plan value, can include multiple values separated by commas"
// @Param firstPayment query string false "Filter by first payment amount, can include multiple values separated by commas"
// @Param portName query string false "Filter by port name, can include multiple values separated by commas"
// @Param carrierName query string false "Filter by carrier name, can include multiple values separated by commas"
// @Param sim query string false "Filter by SIM, can include multiple values separated by commas"
// @Param sim query string false "Filter by SIM, can include multiple values separated by commas"
// @Param idVerified query string false "Filter by ID verification status, can include multiple values separated by commas"
// @Param startDate query string false "Filter by start date using this filter 01/02/2006"
// @Param endDate query string false "Filter by end date date using this filter 01/02/2006"
// @Produce json
// @Success 200 {object} sales.GetSalesPaginationRes
// @Failure 404 {object} sales.GetSalesPaginationRes "Sales not found"
// @Failure 500 {object} sales.GetSalesPaginationRes "Internal server error"
// @Router /customer/sales/listing [get]
func FetcSalesWithPagination(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))
	storeName := c.Query("storeName", "")
	sortBy := c.Query("sortBy", "displayedDate")
	sortOrder := c.Query("sortOrder", "descending")
	number := c.Query("number", "")
	vpOrderNumber := c.Query("vpOrderNumber", "")
	repName := c.Query("repName", "")
	repId := c.Query("repId", "")
	modelSku := c.Query("modelSku", "")
	imei := c.Query("imei", "")
	planValue := c.Query("plan", "")
	firstPayment := c.Query("firstPayment", "")
	portName := c.Query("port", "")
	carrierName := c.Query("carrier", "")
	sim := c.Query("sim", "")
	idVerified := c.Query("idVerified", "")
	autoPay := c.Query("autoPay", "")
	typ := c.Query("type", "")
	// dateTime := c.Query("dateTime", "")
	startDateStr := c.Query("startDate", "")
	endDateStr := c.Query("endDate", "")
	tspId := c.Query("tspId", "")
	lineNumber := c.Query("line")
	storeId := c.Query("storeId", "")
	protection := c.Query("protection", "")
	twAccount := c.Query("twAccount", "")
	redHot := c.Query("redHot", "")
	googleReview := c.Query("googleReview", "")
	rewards := c.Query("rewards", "")
	ildSetup := c.Query("ildSetup", "")
	emailVerify := c.Query("emailVerify", "")

	if storeId == "" {
		return c.Status(fiber.StatusOK).JSON(sales.GetSalesPaginationRes{
			Status:  true,
			Message: "No sales found",
			Data: sales.SalesPaginationResponse{
				SalesRes: []sales.GetSalesRes{},
			},
		})
	}

	var sortDirection int
	if sortOrder == "ascending" {
		sortDirection = 1
	} else if sortOrder == "descending" {
		sortDirection = -1
	} else {
		sortDirection = -1
	}

	salesColl := database.GetCollection("sale")

	middlewareData := middleware.GetMiddlewareData(c)

	var user entity.VeryUserEntity
	userFilter := bson.M{"_id": middlewareData.Id}
	err := database.GetCollection("user").FindOne(ctx, userFilter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(sales.GetSalesPaginationRes{
				Status:  false,
				Message: "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesPaginationRes{
			Status:  false,
			Message: "internal server error ",
		})
	}

	filter := bson.M{
		"isDeleted": false,
	}

	if storeId != "" {
		storeObjId, err := primitive.ObjectIDFromHex(storeId)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesPaginationRes{
				Status:  false,
				Message: "failed to convert ObjectId",
			})
		}
		filter["store.id"] = storeObjId
	}

	var multipleFilter []bson.M

	if storeName != "" {
		storeNames := strings.Split(storeName, ",")
		var storeValues []string
		for _, storeName := range storeNames {
			storeName = strings.TrimSpace(storeName)
			if storeName != "" {
				storeValues = append(storeValues, storeName)
			}
		}
		if len(storeValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"store.storeName": bson.M{"$in": storeValues}})
		}
	}

	if number != "" {
		numbers := strings.Split(number, ",")
		var numberValues []string
		for _, number := range numbers {
			number = strings.TrimSpace(number)
			if number != "" {
				numberValues = append(numberValues, number)
			}
		}
		if len(numberValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"number": bson.M{"$in": numberValues}})
		}
	}
	if vpOrderNumber != "" {
		vpOrderNumbers := strings.Split(vpOrderNumber, ",")
		for _, s := range vpOrderNumbers {
			numberInt, err := strconv.ParseInt(s, 10, 64)
			if err == nil {
				multipleFilter = append(multipleFilter, bson.M{"vpOrderNumber": numberInt})
			} else {
				return c.Status(fiber.StatusBadRequest).JSON(sales.GetSalesPaginationRes{
					Status:  false,
					Message: "Invalid tsp value format, expected integer.",
				})
			}
		}
	}

	if startDateStr != "" && endDateStr != "" {
		// Parse startDate
		startParsed, err := parseDate(strings.TrimSpace(startDateStr))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(sales.GetSalesPaginationRes{
				Status:  false,
				Message: "Invalid startDate format. Please use MM/DD/YYYY.",
			})
		}
		startOfDay := time.Date(startParsed.Year(), startParsed.Month(), startParsed.Day(), 0, 0, 0, 0, time.UTC)

		// Parse endDate
		endParsed, err := parseDate(strings.TrimSpace(endDateStr))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(sales.GetSalesPaginationRes{
				Status:  false,
				Message: "Invalid endDate format. Please use MM/DD/YYYY.",
			})
		}
		endOfDay := time.Date(endParsed.Year(), endParsed.Month(), endParsed.Day(), 23, 59, 59, 999999999, time.UTC)

		// Apply range filter
		multipleFilter = append(multipleFilter, bson.M{
			"displayedDate": bson.M{
				"$gte": startOfDay,
				"$lte": endOfDay,
			},
		})
	}

	if firstPayment != "" {
		payments := strings.Split(firstPayment, ",")
		for _, payment := range payments {
			payment = strings.TrimSpace(payment)
			if payment == "" {
				continue
			}

			floatVal, err := strconv.ParseFloat(payment, 64)
			if err != nil {
				continue
			}

			multipleFilter = append(multipleFilter, bson.M{"monthly": floatVal})
		}
	}

	if sim != "" {
		sims := strings.Split(sim, ",")
		var simValues []string
		for _, carrier := range sims {
			carrier = strings.TrimSpace(carrier)
			if carrier != "" {
				simValues = append(simValues, carrier)
			}
		}
		if len(simValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"sim": bson.M{"$in": simValues}})
		}
	}

	if idVerified != "" {
		ids := strings.Split(idVerified, ",")
		var boolValues []bool

		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			boolValue, err := strconv.ParseBool(id)
			if err == nil {
				boolValues = append(boolValues, boolValue)
			}
		}

		if len(boolValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"idVerify": bson.M{"$in": boolValues}})
		}
	}

	if protection != "" {
		ids := strings.Split(protection, ",")
		var boolValues []bool

		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			boolValue, err := strconv.ParseBool(id)
			if err == nil {
				boolValues = append(boolValues, boolValue)
			}
		}

		if len(boolValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"protection": bson.M{"$in": boolValues}})
		}
	}

	if redHot != "" {
		ids := strings.Split(redHot, ",")
		var boolValues []bool

		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			boolValue, err := strconv.ParseBool(id)
			if err == nil {
				boolValues = append(boolValues, boolValue)
			}
		}

		if len(boolValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"redHot": bson.M{"$in": boolValues}})
		}
	}

	if emailVerify != "" {
		ids := strings.Split(emailVerify, ",")
		var boolValues []bool

		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			boolValue, err := strconv.ParseBool(id)
			if err == nil {
				boolValues = append(boolValues, boolValue)
			}
		}

		if len(boolValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"emailVerify": bson.M{"$in": boolValues}})
		}
	}

	if googleReview != "" {
		ids := strings.Split(googleReview, ",")
		var boolValues []bool

		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			boolValue, err := strconv.ParseBool(id)
			if err == nil {
				boolValues = append(boolValues, boolValue)
			}
		}

		if len(boolValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"googleReview": bson.M{"$in": boolValues}})
		}
	}

	if ildSetup != "" {
		ids := strings.Split(ildSetup, ",")
		var boolValues []bool

		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			boolValue, err := strconv.ParseBool(id)
			if err == nil {
				boolValues = append(boolValues, boolValue)
			}
		}

		if len(boolValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"ildSetup": bson.M{"$in": boolValues}})
		}
	}

	if rewards != "" {
		ids := strings.Split(rewards, ",")
		var boolValues []bool

		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			boolValue, err := strconv.ParseBool(id)
			if err == nil {
				boolValues = append(boolValues, boolValue)
			}
		}

		if len(boolValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"rewards": bson.M{"$in": boolValues}})
		}
	}

	if autoPay != "" {
		ids := strings.Split(autoPay, ",")
		var boolValues []bool

		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			boolValue, err := strconv.ParseBool(id)
			if err == nil {
				boolValues = append(boolValues, boolValue)
			}
		}

		if len(boolValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"autopay": bson.M{"$in": boolValues}})
		}
	}

	if twAccount != "" {
		ids := strings.Split(twAccount, ",")
		var boolValues []bool

		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			boolValue, err := strconv.ParseBool(id)
			if err == nil {
				boolValues = append(boolValues, boolValue)
			}
		}

		if len(boolValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"twAccount": bson.M{"$in": boolValues}})
		}
	}

	if lineNumber != "" {
		lineNumbers := strings.Split(lineNumber, ",")
		for _, s := range lineNumbers {
			numberInt, err := strconv.ParseInt(s, 10, 64)
			if err == nil {
				multipleFilter = append(multipleFilter, bson.M{"line": numberInt})
			} else {
				return c.Status(fiber.StatusBadRequest).JSON(sales.GetSalesPaginationRes{
					Status:  false,
					Message: "Invalid tsp value format, expected integer.",
				})
			}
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
			multipleFilter = append(multipleFilter, bson.M{"number": bson.M{"$in": numberValues}})
		}
	}

	if repName != "" {
		repNames := strings.Split(repName, ",")
		var repNameValues []string
		for _, r := range repNames {
			r = strings.TrimSpace(r)
			if r != "" {
				repNameValues = append(repNameValues, r)
			}
		}
		if len(repNameValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"user.id": bson.M{"$in": repNameValues}})
		}
	}

	if repId != "" {
		repIds := strings.Split(repId, ",")
		var repIdValues []string
		for _, r := range repIds {
			r = strings.TrimSpace(r)
			if r != "" {
				repIdValues = append(repIdValues, r)
			}
		}
		if len(repIdValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"repId": bson.M{"$in": repIdValues}})
		}
	}

	if modelSku != "" {
		modelSkus := strings.Split(modelSku, ",")
		var skuValues []string
		for _, s := range modelSkus {
			s = strings.TrimSpace(s)
			if s != "" {
				skuValues = append(skuValues, s)
			}
		}
		if len(skuValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"modelSku.commonName": bson.M{"$in": skuValues}})
		}
	}

	if imei != "" {
		imeis := strings.Split(imei, ",")
		var imeiValues []string
		for _, i := range imeis {
			i = strings.TrimSpace(i)
			if i != "" {
				imeiValues = append(imeiValues, i)
			}
		}
		if len(imeiValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"imei": bson.M{"$in": imeiValues}})
		}
	}

	if planValue != "" {
		plans := strings.Split(planValue, ",")
		var planValues []string
		for _, p := range plans {
			p = strings.TrimSpace(p)
			if p != "" {
				planValues = append(planValues, p)
			}
		}
		if len(planValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"plan.name": bson.M{"$in": planValues}})
		}
	}

	if portName != "" {
		ports := strings.Split(portName, ",")
		var portValues []string
		for _, p := range ports {
			p = strings.TrimSpace(p)
			if p != "" {
				portValues = append(portValues, p)
			}
		}
		if len(portValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"port.name": bson.M{"$in": portValues}})
		}
	}

	if carrierName != "" {
		carriers := strings.Split(carrierName, ",")
		var carrierValues []string
		for _, c := range carriers {
			c = strings.TrimSpace(c)
			if c != "" {
				carrierValues = append(carrierValues, c)
			}
		}
		if len(carrierValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"carrier.name": bson.M{"$in": carrierValues}})
		}
	}

	if typ != "" {
		types := strings.Split(typ, ",")
		var typeValues []string
		for _, t := range types {
			t = strings.TrimSpace(t)
			if t != "" {
				typeValues = append(typeValues, t)
			}
		}
		if len(typeValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"type": bson.M{"$in": typeValues}})
		}
	}

	if tspId != "" {
		tspIds := strings.Split(tspId, ",")
		var tspIdValues []string
		for _, t := range tspIds {
			t = strings.TrimSpace(t)
			if t != "" {
				tspIdValues = append(tspIdValues, t)
			}
		}
		if len(tspIdValues) > 0 {
			multipleFilter = append(multipleFilter, bson.M{"user.tspId": bson.M{"$in": tspIdValues}})
		}
	}

	// if len(multipleFilter) > 0 {
	// 	filter["$or"] = multipleFilter
	// }

	for _, f := range multipleFilter {
		for k, v := range f {
			filter[k] = v
		}
	}

	// abc, _ := json.Marshal(filter)
	// fmt.Println(string(abc))

	sortField := "displayedDate"
	if sortBy == "repName" {
		sortField = "user.firstName"
	} else if sortBy == "storeName" {
		sortField = "store.storeName"
	} else if sortBy == "number" {
		sortField = "number"
	} else if sortBy == "vpOrderNumber" {
		sortField = "vpOrderNumber"
	} else if sortBy == "modelSku" {
		sortField = "modelSku.commonName"
	} else if sortBy == "imei" {
		sortField = "imei"
	} else if sortBy == "plan" {
		sortField = "plan.name"
	} else if sortBy == "firstPayment" {
		sortField = "monthly"
	} else if sortBy == "port" {
		sortField = "port.name"
	} else if sortBy == "carrier" {
		sortField = "carrier.name"
	} else if sortBy == "sim" {
		sortField = "sim"
	} else if sortBy == "idVerified" {
		sortField = "idVerified"
	} else if sortBy == "autoPay" {
		sortField = "autoPay"
	} else if sortBy == "type" {
		sortField = "type"
	} else if sortBy == "tspId" {
		sortField = "user.tspId"
	} else if sortBy == "line" {
		sortField = "line"
	} else if sortBy == "dateTime" {
		sortField = "displayedDate"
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

	cursor, err := salesColl.Find(c.Context(), filter, findOptions)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(sales.GetSalesPaginationRes{
				Status:  false,
				Message: "Sales not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesPaginationRes{
			Status:  false,
			Message: "Failed to fetch sales from MongoDB: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := sales.SalesPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		SalesRes:    []sales.GetSalesRes{},
	}

	saleReportPermissions := getUserPermissions(user.Permissions, "salesEntry")

	now := time.Now().UTC()
	for cursor.Next(ctx) {
		var salesData entity.SalesEntity
		err := cursor.Decode(&salesData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesPaginationRes{
				Status:  false,
				Message: "Failed to decode sales data: " + err.Error(),
			})
		}

		isEdit := saleReportPermissions["isEdit"]
		isDelete := saleReportPermissions["isDelete"]

		if middlewareData.Role == "storeAssociate" && salesData.User.Id != middlewareData.Id {
			isEdit = false
			isDelete = false
		}

		if middlewareData.Role != "storeAssociate" {
			duration := now.Sub(salesData.CreatedAt)
			if isEdit {
				if hasSpecificPermission(user.Permissions, "salesEntry", "updateOwnTsp24hr") && duration.Hours() > 24 {
					isEdit = false
				} else if hasSpecificPermission(user.Permissions, "salesEntry", "updateOwnSub24hr") && duration.Hours() > 24 && salesData.User.Id == middlewareData.Id {
					isEdit = false
				}
			}

			if isDelete {
				if hasSpecificPermission(user.Permissions, "salesEntry", "deleteOwnTsp24hr") && duration.Hours() > 24 {
					isDelete = false
				} else if hasSpecificPermission(user.Permissions, "salesEntry", "deleteOwnSub24hr") && duration.Hours() > 24 && salesData.User.Id == middlewareData.Id {
					isDelete = false
				}
			}
		}
		salesRes := sales.GetSalesRes{
			Id:            salesData.Id,
			Type:          salesData.Type,
			VpOrderNumber: salesData.VpOrderNumber,
			TspId:         salesData.User.TspId,
			Store: &sales.Store{
				Id:        salesData.Store.Id,
				StoreName: salesData.Store.StoreName,
			},
			RepName:  salesData.User.FirstName + " " + salesData.User.LastName,
			RepId:    salesData.RepId,
			IsEdit:   isEdit,
			IsAdd:    saleReportPermissions["isAdd"],
			IsView:   saleReportPermissions["isView"],
			IsDelete: isDelete,
			// IsExport:     saleReportPermissions["isExport"],
			DateTime:     salesData.DisplayedDate,
			Number:       salesData.Number,
			ModelSku:     salesData.ModelSku.CommonName,
			Imei:         salesData.Imei,
			IdVerified:   salesData.IdVerify,
			Sim:          salesData.Sim,
			Protection:   salesData.Protection,
			Rewards:      salesData.Rewards,
			GoogleReview: salesData.GoogleReview,
			TwAccount:    salesData.TwAccount,
			IldSetup:     salesData.IldSetup,
			EmailVerify:  salesData.EmailVerify,
			RedHot:       salesData.RedHot,
			AutoPay:      salesData.Autopay,
			Carrier:      salesData.Career.Name,
			Port:         salesData.Port.Name,
			Line:         salesData.Line,
			Plan:         salesData.Plan.Name,
			PlanValue:    salesData.Plan.Value,
			FirstPayment: salesData.Monthly,
			SaleId:       salesData.SaleId,
		}

		response.SalesRes = append(response.SalesRes, salesRes)
	}

	totalCount, err := salesColl.CountDocuments(c.Context(), filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.GetSalesPaginationRes{
			Status:  false,
			Message: "Failed to count sales: " + err.Error(),
		})
	}

	isExportSaleEntry := false
	if user.Permissions != nil {
		for _, permission := range *user.Permissions {
			if permission.Tool == "salesEntry" {
				for _, entity := range permission.Permissions {
					if entity.Tag == "export" {
						isExportSaleEntry = true
						break
					}
				}
			}
		}
	}
	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))
	response.IsExport = isExportSaleEntry

	finalResponse := sales.GetSalesPaginationRes{
		Status:  true,
		Message: "Sales fetched successfully",
		Data:    response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}

func contains(slice []string, item string) bool {
	return slices.Contains(slice, item)
}

func parseDate(dateStr string) (time.Time, error) {
	const layout = "01/02/2006"
	return time.Parse(layout, dateStr)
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
