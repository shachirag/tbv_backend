package sales

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func ImportSales(c *fiber.Ctx) error {
	customerCollection := database.GetCollection("customer")
	salesCollection := database.GetCollection("sale")
	salesEntryCollection := database.GetCollection("salesEntry")
	storeId := c.Query("storeId", "")
	storeObjId, err := primitive.ObjectIDFromHex(storeId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.CustomerResDto{
			Status:  false,
			Message: "Failed to convert objectId",
		})
	}

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to parse form data: " + err.Error(),
		})
	}

	files := form.File["file"]
	if len(files) == 0 {
		return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "No file uploaded",
		})
	}

	filePath := fmt.Sprintf("%s/uploaded_excel.xlsx", os.TempDir())
	if err := c.SaveFile(files[0], filePath); err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to save uploaded file: " + err.Error(),
		})
	}

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to open Excel file: " + err.Error(),
		})
	}
	defer f.Close()

	mergedCells, err := f.GetMergeCells("Sheet1")
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to get merged cells: " + err.Error(),
		})
	}

	rows, err := f.GetRows("Sheet1")
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to read rows from Excel file: " + err.Error(),
		})
	}
	middlewareData := middleware.GetMiddlewareData(c)

	var userData entity.VeryUserEntity
	userColl := database.GetCollection("user")
	err = userColl.FindOne(ctx, bson.M{"_id": middlewareData.Id}).Decode(&userData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Failed to fetch user from MongoDB: " + err.Error(),
		})
	}

	var storeData entity.VeryNewStoreEntity
	storeColl := database.GetCollection("store")
	err = storeColl.FindOne(ctx, bson.M{"_id": storeObjId}).Decode(&storeData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "store not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Failed to fetch store from MongoDB: " + err.Error(),
		})
	}

	var errorMessages []string
	var saleDocs []interface{}

	var customerFirstName, customerLastName, customerEmail, customerAddress string
	var previousCustomerFirstName, previousCustomerLastName, previousCustomerEmail, previousCustomerAddress string
	var previousDisplayedDate time.Time
	var previousSaleId string

	for i, row := range rows {
		if i == 0 {
			continue
		}
		if len(row) < 21 || len(row) > 21 {
			errorMessages = append(errorMessages, fmt.Sprintf("Row %d has insufficient columns. Expected 21 columns but found %d.", i+1, len(row)))
			continue
		}

		if isMerged(mergedCells, 0, i) {
			if row[0] != "" {
				customerFirstName = row[0]
				previousCustomerFirstName = customerFirstName
			}
		} else if row[0] != "" {
			customerFirstName = row[0]
			previousCustomerFirstName = customerFirstName
			previousSaleId = primitive.NewObjectID().Hex()
		} else {
			customerFirstName = previousCustomerFirstName
		}

		if isMerged(mergedCells, 1, i) {
			if row[1] != "" {
				customerLastName = row[1]
				previousCustomerLastName = customerLastName
			}
		} else if row[1] != "" {
			customerLastName = row[1]
			previousCustomerLastName = customerLastName
		} else {
			customerLastName = previousCustomerLastName
		}

		if isMerged(mergedCells, 2, i) {
			if row[2] != "" {
				customerEmail = row[2]
				previousCustomerEmail = customerEmail
			}
		} else if row[2] != "" {
			customerEmail = row[2]
			previousCustomerEmail = customerEmail
		} else {
			customerEmail = previousCustomerEmail
		}

		if isMerged(mergedCells, 3, i) {
			if row[3] != "" {
				customerAddress = row[3]
				previousCustomerAddress = customerAddress
			}
		} else if row[3] != "" {
			customerAddress = row[3]
			previousCustomerAddress = customerAddress
		} else {
			customerAddress = previousCustomerAddress
		}

		var displayedDate time.Time
		if isMerged(mergedCells, 4, i) {
			if row[4] != "" {
				parsedDate, err := getExcelDate(strings.TrimSpace(row[4]))
				if err == nil {
					displayedDate = *parsedDate
					previousDisplayedDate = displayedDate
				} else {
					errorMessages = append(errorMessages, fmt.Sprintf("Invalid date format in row %d", i+1))
					continue
				}
			} else {
				displayedDate = previousDisplayedDate
			}
		} else if row[4] != "" {
			parsedDate, err := getExcelDate(strings.TrimSpace(row[4]))
			if err == nil {
				displayedDate = *parsedDate
				previousDisplayedDate = displayedDate
			} else {
				errorMessages = append(errorMessages, fmt.Sprintf("Invalid date format in row %d", i+1))
				continue
			}
		} else {
			displayedDate = previousDisplayedDate
		}
		lineNumber, _ := strconv.ParseInt(row[5], 10, 64)
		planName := row[6]
		phoneNumber := row[7]
		modelSkuName := row[8]
		imei := row[9]
		sim := row[10]
		carrierName := row[11]
		portName := row[12]
		today, _ := strconv.ParseFloat(row[13], 64)
		monthly, _ := strconv.ParseFloat(row[14], 64)
		pin := row[15]
		notes := row[16]
		vpOrderNumber, _ := strconv.ParseInt(row[17], 10, 64)
		idVeriff := row[18]
		autoPay := row[19]
		saleType := row[20]

		if customerFirstName == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("First Name is required in row %d", i+1))
		}
		if customerLastName == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("Last Name is required in row %d", i+1))
		}
		if customerEmail == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("Email is required in row %d", i+1))
		}
		if customerAddress == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("Address is required in row %d", i+1))
		}

		if phoneNumber == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("Phone Number is required in row %d", i+1))
		} else {
			phoneNumberClean := strings.TrimSpace(phoneNumber)

			for _, char := range phoneNumberClean {
				if char < '0' || char > '9' {
					errorMessages = append(errorMessages, fmt.Sprintf("Phone Number must be numeric in row %d", i+1))
					break
				}
			}

			if len(phoneNumberClean) != 10 {
				errorMessages = append(errorMessages, fmt.Sprintf("Phone Number must be 10 digits long in row %d", i+1))
			}
		}
		if row[5] == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("Line number is required in row %d", i+1))
		}
		if row[8] == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("Model/SKU is required in row %d", i+1))
		}
		if row[9] == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("IMEI is required in row %d", i+1))
		}
		if row[10] == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("SIM is required in row %d", i+1))
		}
		if row[11] == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("Carrier name is required in row %d", i+1))
		}
		if row[12] == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("Port name is required in row %d", i+1))
		}
		if row[13] == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("Today is required in row %d", i+1))
		}
		if row[14] == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("Monthly is required in row %d", i+1))
		}
		if row[17] == "" {
			errorMessages = append(errorMessages, fmt.Sprintf("Vp Order number is required in row %d", i+1))
		}

		var customerID primitive.ObjectID
		customerFilter := bson.M{"email": customerEmail, "storeId": storeId}
		customerResult := customerCollection.FindOne(ctx, customerFilter)
		if customerResult.Err() == mongo.ErrNoDocuments {
			newCustomer := entity.CustomerEntity{
				Id:        primitive.NewObjectID(),
				FirstName: customerFirstName,
				LastName:  customerLastName,
				Email:     customerEmail,
				Address:   customerAddress,
				UserId:    middlewareData.Id,
				StoreId:   storeObjId,
				CreatedAt: time.Now().UTC(),
				UpdatedAt: time.Now().UTC(),
			}
			insertResult, err := customerCollection.InsertOne(ctx, newCustomer)
			if err != nil {
				return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
					Status:  false,
					Message: "Failed to insert customer: " + err.Error(),
				})
			}
			customerID = insertResult.InsertedID.(primitive.ObjectID)
		} else {
			var customerDoc bson.M
			_ = customerResult.Decode(&customerDoc)
			customerID = customerDoc["_id"].(primitive.ObjectID)
		}

		var addALine string
		if saleType == "line" {
			addALine = "addALine"
		} else {
			addALine = "newActivation"
		}

		customerEmail = getValueOrPrevious(row[2], &previousCustomerEmail)

		carrierID, carrierNameData, carrierErr := getCarrierID(salesEntryCollection, carrierName)
		if carrierErr != nil {
			errorMessages = append(errorMessages, fmt.Sprintf("Carrier '%s' not found for row %d", carrierName, i+1))
		}
		planResult, _ := getPlanID(salesEntryCollection, planName)
		result, _ := planResult.(struct {
			ID   primitive.ObjectID `bson:"_id"`
			Plan struct {
				Name  string  `bson:"name"`
				Value float64 `bson:"value"`
			} `bson:"plan"`
		})
		modeResult, modelErr := getModelSkuID(salesEntryCollection, modelSkuName)
		if modelErr != nil {
			errorMessages = append(errorMessages, fmt.Sprintf("Model/SKU '%s' not found for row %d", modelSkuName, i+1))
		}
		modelResult, _ := modeResult.(struct {
			ID       primitive.ObjectID `bson:"_id"`
			ModelSku struct {
				CommonName string `bson:"commonName"`
			} `bson:"modelSku"`
		})
		portResult, portError := getPortID(salesEntryCollection, portName)
		if portError != nil {
			errorMessages =
				append(errorMessages, fmt.Sprintf("Port '%s' not found for row %d", portName, i+1))
			continue
		}
		portResultData, _ := portResult.(struct {
			ID   primitive.ObjectID `bson:"_id"`
			Port struct {
				Name string `bson:"name"`
			} `bson:"port"`
		})

		idVerify := false
		autoPayData := false
		if idVeriff == "yes" {
			idVerify = true
		}
		if autoPay == "yes" {
			autoPayData = true
		}

		userFirstName := ""
		userLastName := ""
		switch userData.Role {
		case "dealer":
			userFirstName = userData.Dealer.FirstName
			userLastName = userData.Dealer.LastName
		case "districtManager":
			userFirstName = userData.DistrictManager.FirstName
			userLastName = userData.DistrictManager.LastName
		case "storeManager":
			userFirstName = userData.StoreManager.FirstName
			userLastName = userData.StoreManager.LastName
		case "storeAssistantManager":
			userFirstName = userData.StoreAssistantManager.FirstName
			userLastName = userData.StoreAssistantManager.LastName
		case "storeAssociate":
			userFirstName = userData.StoreAssociate.FirstName
			userLastName = userData.StoreAssociate.LastName
		case "operation":
			userFirstName = userData.Operation.FirstName
			userLastName = userData.Operation.LastName
		default:
			return c.Status(fiber.StatusNotFound).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "Invalid Role",
			})
		}

		saleDoc := entity.SalesEntity{
			Id:            primitive.NewObjectID(),
			Line:          lineNumber,
			SaleId:        previousSaleId,
			DisplayedDate: displayedDate,
			VpOrderNumber: vpOrderNumber,
			Customer: entity.Customer{
				Id:        customerID,
				FirstName: customerFirstName,
				LastName:  customerLastName,
				Email:     customerEmail,
				Address:   customerAddress,
			},
			User: entity.User{
				Id:        middlewareData.Id,
				FirstName: userFirstName,
				LastName:  userLastName,
				TspId:     &storeData.TspId,
				// Role:      userData.Role,
			},
			Store: entity.Store{
				Id:        storeObjId,
				StoreName: storeData.BusinessName,
			},
			Plan: entity.Plan{
				Id:    result.ID,
				Name:  result.Plan.Name,
				Value: result.Plan.Value,
			},
			ModelSku: entity.ModelSku{
				Id:         modelResult.ID,
				CommonName: modelResult.ModelSku.CommonName,
			},
			Port: entity.Port{
				Id:   portResultData.ID,
				Name: portResultData.Port.Name,
			},
			Number:    phoneNumber,
			Imei:      imei,
			Sim:       sim,
			IdVerify:  idVerify,
			Autopay:   autoPayData,
			Today:     today,
			Monthly:   monthly,
			Pins:      &pin,
			Notes:     &notes,
			Type:      addALine,
			IsDeleted: false,
			Career: entity.Career{
				Id:   carrierID,
				Name: carrierNameData,
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		saleDocs = append(saleDocs, saleDoc)
	}

	if len(errorMessages) > 0 {
		return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Some rows failed to process",
			Errors:  errorMessages,
		})
	}

	if len(saleDocs) > 0 {
		_, err := salesCollection.InsertMany(ctx, saleDocs)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: "Failed to insert sales data: " + err.Error(),
			})
		}
	}

	return c.JSON(salesentry.AddPlanFromExcelResDto{
		Status:  true,
		Message: "Successfully imported data",
	})
}

func getExcelDate(dateStr string) (*time.Time, error) {
	dateStrFinal := strings.ReplaceAll(strings.TrimSpace(dateStr), "-", "/")
	dateArr := strings.Split(dateStrFinal, "/")
	if len(dateArr) != 3 {
		return nil, errors.New("invalid date format: expected")
	}
	yearStr := dateArr[2]
	if len(yearStr) == 2 {
		yearStr = "20" + yearStr
	}
	dateFinal := dateArr[0] + "/" + dateArr[1] + "/" + yearStr
	finalDate, err := time.Parse("01/02/2006", dateFinal)
	if err != nil {
		return nil, errors.New("failed to parse date: " + err.Error())
	}

	return &finalDate, nil
}

func getCarrierID(collection *mongo.Collection, name string) (primitive.ObjectID, string, error) {
	filter := bson.M{"type": "Carrier", "carrier.planDropDown": name, "isDeleted": false}

	projection := bson.M{"_id": 1, "carrier.planDropDown": 1}

	var result struct {
		ID      primitive.ObjectID `bson:"_id"`
		Carrier struct {
			PlanDropDown string `bson:"planDropDown"`
		} `bson:"carrier"`
	}

	err := collection.FindOne(ctx, filter, options.FindOne().SetProjection(projection)).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return primitive.NilObjectID, "", fmt.Errorf("Carrier not found")
		}
		return primitive.NilObjectID, "", fmt.Errorf("failed to find Carrier: %v", err)
	}

	return result.ID, result.Carrier.PlanDropDown, nil
}

func getPlanID(collection *mongo.Collection, name string) (interface{}, error) {
	currentTime := time.Now().UTC()
	currentDate := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), 0, 0, 0, 0, time.UTC)
	filter := bson.M{
		"type": "Plan",
		"$and": []bson.M{
			{"plan.startDate": bson.M{"$lte": currentDate}},
			{"plan.endDate": bson.M{"$gte": currentDate}},
		},
		"plan.name": name,
		"isDeleted": false,
	}

	projection := bson.M{
		"_id":        1,
		"plan.name":  1,
		"plan.value": 1,
	}

	var result struct {
		ID   primitive.ObjectID `bson:"_id"`
		Plan struct {
			Name  string  `bson:"name"`
			Value float64 `bson:"value"`
		} `bson:"plan"`
	}

	err := collection.FindOne(ctx, filter, options.FindOne().SetProjection(projection)).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("Plan not found")
		}
		return nil, fmt.Errorf("failed to find Plan: %v", err)
	}
	return result, nil
}

func getModelSkuID(collection *mongo.Collection, name string) (interface{}, error) {
	currentTime := time.Now().UTC()
	currentDate := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), 0, 0, 0, 0, time.UTC)
	filter := bson.M{
		"type": "Model/SKU",
		"$and": []bson.M{
			{"modelSku.startDate": bson.M{"$lte": currentDate}},
			{"modelSku.endDate": bson.M{"$gte": currentDate}},
		},
		"modelSku.commonName": name,
		"isDeleted":           false,
	}

	projection := bson.M{
		"_id":                 1,
		"modelSku.commonName": 1,
	}

	var result struct {
		ID       primitive.ObjectID `bson:"_id"`
		ModelSku struct {
			CommonName string `bson:"commonName"`
		} `bson:"modelSku"`
	}

	err := collection.FindOne(ctx, filter, options.FindOne().SetProjection(projection)).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("Model Sku not found")
		}
		return nil, fmt.Errorf("failed to find Model Sku: %v", err)
	}

	return result, nil
}

func getPortID(collection *mongo.Collection, name string) (interface{}, error) {
	currentTime := time.Now().UTC()
	currentDate := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), 0, 0, 0, 0, time.UTC)
	filter := bson.M{
		"type": "Port",
		"$and": []bson.M{
			{"port.startDate": bson.M{"$lte": currentDate}},
			{"port.endDate": bson.M{"$gte": currentDate}},
		},
		"port.name": name,
		"isDeleted": false,
	}

	projection := bson.M{
		"_id":       1,
		"port.name": 1,
	}

	var result struct {
		ID   primitive.ObjectID `bson:"_id"`
		Port struct {
			Name string `bson:"name"`
		} `bson:"port"`
	}

	err := collection.FindOne(ctx, filter, options.FindOne().SetProjection(projection)).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("Model Sku not found")
		}
		return nil, fmt.Errorf("failed to find Model Sku: %v", err)
	}

	return result, nil
}
func isMerged(mergedCells []excelize.MergeCell, col, row int) bool {
	for _, merge := range mergedCells {
		startCell := merge.GetStartAxis()
		endCell := merge.GetEndAxis()
		if isInRange(startCell, endCell, col, row) {
			return true
		}
	}
	return false
}

func isInRange(startCell, endCell string, col, row int) bool {
	startCol, startRow, _ := excelize.CellNameToCoordinates(startCell)
	endCol, endRow, _ := excelize.CellNameToCoordinates(endCell)

	return (col >= startCol && col <= endCol && row >= startRow && row <= endRow)
}

func getValueOrPrevious(current string, previous *string) string {
	if current != "" {
		*previous = current
		return current
	}
	return *previous
}
