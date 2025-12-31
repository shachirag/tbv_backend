package sales

import (
	"context"
	"fmt"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Edit SalesChirag godoc
// @Summary Edit or add sales data for Chirag
// @Description Edit or add sales data including updating existing sales and adding new ones. Also handles customer creation if needed.
// @Tags Sales
// @Accept json
// @Produce json
// @Param saleId query string true "Sale ID" // The ID of the sale to update
// @Param body body sales.EditSalesChiragReqDto true "Sales Data" // Request body with sales information to edit or add
// @Success 200 {object} sales.AddSalesResDto "Sales updated or added successfully"
// @Failure 400 {object} sales.AddSalesResDto "Invalid request or missing parameters"
// @Failure 404 {object} sales.AddSalesResDto "User or Customer not found"
// @Failure 500 {object} sales.AddSalesResDto "Internal Server Error"
// @Router /sales/edit [put]
func EditSalesChirag(c *fiber.Ctx) error {
	var (
		salesColl = database.GetCollection("sale")
		data      sales.EditSalesChiragReqDto
	)

	middlewareData := middleware.GetMiddlewareData(c)

	saleId := c.Query("saleId")
	if saleId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Missing saleId in query parameters",
		})
	}

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Invalid request body: " + err.Error(),
		})
	}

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

	isUpdateOwnSub := false
	isUpdateOwnSub24hr := false
	if userData.Permissions != nil {
		for _, permission := range *userData.Permissions {
			if permission.Tool == "salesEntry" {
				for _, entity := range permission.Permissions {
					if entity.SubPermissions != nil {
						for _, subPermissions := range *entity.SubPermissions {
							if subPermissions.Tag == "updateOwnSub" {
								isUpdateOwnSub = true
							}
							if subPermissions.Tag == "updateOwnSub24hr" {
								isUpdateOwnSub24hr = true
							}
						}
					}
				}
			}
		}
	}

	var storeData entity.VeryNewStoreEntity
	storeColl := database.GetCollection("store")
	err = storeColl.FindOne(ctx, bson.M{"_id": data.StoreId}).Decode(&storeData)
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

	var salesData entity.SalesEntity
	err = database.GetCollection("sale").FindOne(ctx, bson.M{"saleId": saleId, "isDeleted": false}).Decode(&salesData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.DeleteSaleResDto{
			Status:  false,
			Message: "Failed to fetch sale: " + err.Error(),
		})
	}

	if isUpdateOwnSub || isUpdateOwnSub24hr {
		if salesData.User.Id != middlewareData.Id {
			return c.Status(fiber.StatusForbidden).JSON(sales.DeleteSaleResDto{
				Status:  false,
				Message: "You do not have permission to edit this sale.",
			})
		}

		if isUpdateOwnSub24hr {
			twentyFourHoursAgo := time.Now().UTC().Add(-24 * time.Hour)
			if salesData.CreatedAt.Before(twentyFourHoursAgo) {
				return c.Status(fiber.StatusForbidden).JSON(sales.DeleteSaleResDto{
					Status:  false,
					Message: "You cannot edit this sale. 24 hours have passed since its creation.",
				})
			}
		}
	}

	displayedDate, err := time.Parse("02-01-2006", data.DisplayDate)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Invalid display date format: " + err.Error(),
		})
	}

	var firstName string
	var lastName string
	var customerEmail string
	var customerAddress string
	var assignCustomerId primitive.ObjectID
	if data.OldCustomerId != nil {
		var existingCustomer entity.CustomerEntity
		err := database.GetCollection("customer").FindOne(ctx, bson.M{"_id": *data.OldCustomerId}).Decode(&existingCustomer)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "Failed to fetch old customer: " + err.Error(),
			})
		}
		firstName = existingCustomer.FirstName
		lastName = existingCustomer.LastName
		customerEmail = existingCustomer.Email
		customerAddress = existingCustomer.Address
		assignCustomerId = existingCustomer.Id
	} else if data.NewCustomer != nil {
		id := primitive.NewObjectID()
		var existingCustomer entity.CustomerEntity
		err := database.GetCollection("customer").FindOne(ctx, bson.M{
			"email":   data.NewCustomer.Email,
			"storeId": data.StoreId,
		}).Decode(&existingCustomer)

		if err == nil {
			return c.Status(fiber.StatusBadRequest).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "Customer with this email already exists in this store.",
			})
		}
		if err != mongo.ErrNoDocuments {
			return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "Failed to check customer existence: " + err.Error(),
			})
		}

		var dealerData entity.VeryUserEntity
		userColl := database.GetCollection("user")
		err = userColl.FindOne(ctx, bson.M{"_id": storeData.Dealer.Id}).Decode(&dealerData)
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

		dealerDin := ""
		if dealerData.Din != nil {
			dealerDin = *dealerData.Din
		}

		newSuffix := 1 // Default suffix
		if dealerDin != "" {
			filter := bson.M{"cin": bson.M{"$regex": "^" + dealerDin}}
			count, err := database.GetCollection("customer").CountDocuments(context.TODO(), filter)
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(sales.AddSalesResDto{
					Status:  false,
					Message: "Failed to check existing customer CINs",
				})
			}

			// If some customers exist with this DIN prefix, increase the suffix
			if count > 0 {
				newSuffix = int(count) + 1
			}
		}
 
		newSuffixStr := fmt.Sprintf("%06d", newSuffix)
		finalCin := dealerDin + newSuffixStr
		newCustomer := entity.CustomerEntity{
			Id:        id,
			FirstName: data.NewCustomer.FirstName,
			LastName:  data.NewCustomer.LastName,
			Email:     data.NewCustomer.Email,
			Cin:       finalCin,
			Address:   data.NewCustomer.Address,
			CreatedAt: time.Now().UTC(),
			UserId:    middlewareData.Id,
			StoreId:   data.StoreId,
			UpdatedAt: time.Now().UTC(),
		}

		_, err = database.GetCollection("customer").InsertOne(ctx, newCustomer)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
				Status:  false,
				Message: "Failed to create new customer: " + err.Error(),
			})
		}
		firstName = newCustomer.FirstName
		lastName = newCustomer.LastName
		customerEmail = newCustomer.Email
		customerAddress = newCustomer.Address
		assignCustomerId = newCustomer.Id
		// fmt.Println(customerId)
	}

	var newSales []interface{}
	var updateOperations []mongo.WriteModel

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

	for _, sale := range data.Sales {
		if sale.Id == nil {
			otpRepId := utils.Generate6DigitOtp()
			newSales = append(newSales, entity.SalesEntity{
				Id:            primitive.NewObjectID(),
				Line:          sale.Line,
				SaleId:        saleId,
				DisplayedDate: displayedDate,
				VpOrderNumber: sale.VpOrderNumber,
				RepId:         otpRepId,
				User: entity.User{
					Id:        middlewareData.Id,
					FirstName: userFirstName,
					LastName:  userLastName,
					TspId:     &storeData.TspId,
					// Role:      userData.Role,
				},
				Store: entity.Store{
					Id:        data.StoreId,
					StoreName: storeData.BusinessName,
				},
				Customer: entity.Customer{
					Id:        assignCustomerId,
					FirstName: firstName,
					LastName:  lastName,
					Email:     customerEmail,
					Address:   customerAddress,
				},
				RedHot: sale.RedHot,
				Plan: entity.Plan{
					Id:    sale.Plan.Id,
					Name:  sale.Plan.Name,
					Value: sale.Plan.Value,
				},
				Number:       sale.Number,
				Protection:   sale.Protection,
				Rewards:      sale.Rewards,
				GoogleReview: sale.GoogleReview,
				EmailVerify:  sale.EmailVerify,
				TwAccount:    sale.TwAccount,
				IldSetup:     sale.IldSetup,
				ModelSku: entity.ModelSku{
					Id:         sale.ModelSku.Id,
					CommonName: sale.ModelSku.Name,
				},
				Imei:      sale.Imei,
				Sim:       sale.Sim,
				Career:    entity.Career{Id: sale.Career.Id, Name: sale.Career.Name},
				Port:      entity.Port{Id: sale.Port.Id, Name: sale.Port.Name},
				IdVerify:  sale.IdVerify,
				Autopay:   sale.Autopay,
				Today:     sale.Today,
				Monthly:   sale.Monthly,
				Pins:      sale.Pins,
				Notes:     sale.Notes,
				Type:      sale.Type,
				IsDeleted: false,
				CreatedAt: time.Now().UTC(),
				UpdatedAt: time.Now().UTC(),
			})
		} else {
			objectId := *sale.Id
			updateOperations = append(updateOperations, mongo.NewUpdateOneModel().
				SetFilter(bson.M{"_id": objectId}).
				SetUpdate(bson.M{
					"$set": bson.M{
						"line":                sale.Line,
						"saleId":              saleId,
						"displayedDate":       displayedDate,
						"vpOrderNumber":       sale.VpOrderNumber,
						"plan":                sale.Plan,
						"number":              sale.Number,
						"modelSku.id":         sale.ModelSku.Id,
						"modelSku.commonName": sale.ModelSku.Name,
						"imei":                sale.Imei,
						"sim":                 sale.Sim,
						"carrier":             sale.Career,
						"port":                sale.Port,
						"idVerify":            sale.IdVerify,
						"autopay":             sale.Autopay,
						"today":               sale.Today,
						"protection":          sale.Protection,
						"redHot":              sale.RedHot,
						"rewards":             sale.Rewards,
						"googleReview":        sale.GoogleReview,
						"emailVerify":         sale.EmailVerify,
						"twAccount":           sale.TwAccount,
						"ildSetup":            sale.IldSetup,
						"monthly":             sale.Monthly,
						"pins":                sale.Pins,
						"notes":               sale.Notes,
						"type":                sale.Type,
						"updatedAt":           time.Now().UTC(),
					},
				}),
			)
		}
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {
		if len(data.RemoveSale) > 0 {
			var bulkOperations []mongo.WriteModel

			for _, saleID := range data.RemoveSale {
				filter := bson.M{"_id": saleID}
				update := bson.M{"$set": bson.M{"isDeleted": true}}

				bulkOperations = append(bulkOperations, mongo.NewUpdateOneModel().
					SetFilter(filter).
					SetUpdate(update))
			}

			_, err := salesColl.BulkWrite(sessCtx, bulkOperations)
			if err != nil {
				return nil, fmt.Errorf("failed to mark sales as deleted: %w", err)
			}
		}

		if len(updateOperations) > 0 {
			_, err = salesColl.BulkWrite(sessCtx, updateOperations)
			if err != nil {
				return nil, err
			}
		}

		if len(newSales) > 0 {
			_, err = salesColl.InsertMany(sessCtx, newSales)
			if err != nil {
				return nil, err
			}
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(sales.AddSalesResDto{
		Status:  true,
		Message: "Sales updated or added successfully",
	})
}
