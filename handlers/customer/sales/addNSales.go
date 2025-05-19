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

// @Summary add sales
// @Description add sales
// @Tags customer
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param customer body sales.AddSalesReqDto true "add ales entry"
// @Produce json
// @Success 200 {object} sales.AddSalesResDto
// @Router /customer/sales/add-sales [post]
func AddSales(c *fiber.Ctx) error {

	var (
		salesColl = database.GetCollection("sale")
		data      sales.AddSalesReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: err.Error(),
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

	var dealerData entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": storeData.Dealer.Id}).Decode(&storeData)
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

	customerId := primitive.NewObjectID()
	var firstName string
	var lastName string
	var customerEmail string
	var customerAddress string
	var assignCustomerId primitive.ObjectID
	if data.Type == "newCustomer" {
		if data.NewCustomer != nil {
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
				Id:        customerId,
				FirstName: data.NewCustomer.FirstName,
				LastName:  data.NewCustomer.LastName,
				Email:     data.NewCustomer.Email,
				Cin:       finalCin,
				Address:   data.NewCustomer.Address,
				UserId:    middlewareData.Id,
				StoreId:   data.StoreId,
				CreatedAt: time.Now().UTC(),
				UpdatedAt: time.Now().UTC(),
			}
			_, err = database.GetCollection("customer").InsertOne(ctx, newCustomer)
			if err != nil {
				return c.Status(500).JSON(sales.AddSalesResDto{
					Status:  false,
					Message: "Failed to create new customer: " + err.Error(),
				})
			}
			firstName = newCustomer.FirstName
			lastName = newCustomer.LastName
			customerEmail = newCustomer.Email
			customerAddress = newCustomer.Address
			assignCustomerId = newCustomer.Id
		}
	} else if data.OldCustomerId != nil {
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
	}

	displayedDate, err := time.Parse("02-01-2006", data.DisplayDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "invalid date format: " + err.Error(),
		})
	}

	saleId := primitive.NewObjectID().Hex()
	var salesDocs []any
	for _, sale := range data.Sales {
		newSaleId := primitive.NewObjectID()
		otpRepId := utils.Generate6DigitOtp()
		salesDocs = append(salesDocs, entity.SalesEntity{
			Id:            newSaleId,
			Line:          sale.Line,
			SaleId:        saleId,
			RepId:         otpRepId,
			DisplayedDate: displayedDate,
			VpOrderNumber: sale.VpOrderNumber,
			Customer: entity.Customer{
				Id:        assignCustomerId,
				FirstName: firstName,
				LastName:  lastName,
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
				Id:        data.StoreId,
				StoreName: storeData.BusinessName,
			},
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
			RedHot:       sale.RedHot,
			IldSetup:     sale.IldSetup,
			ModelSku: entity.ModelSku{
				Id:         sale.ModelSku.Id,
				CommonName: sale.ModelSku.Name,
			},
			Imei: sale.Imei,
			Sim:  sale.Sim,
			Career: entity.Career{
				Id:   sale.Career.Id,
				Name: sale.Career.Name,
			},
			Port: entity.Port{
				Id:   sale.Port.Id,
				Name: sale.Port.Name,
			},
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
	}

	_, err = salesColl.InsertMany(ctx, salesDocs)
	if err != nil {
		return c.Status(500).JSON(sales.AddSalesResDto{
			Status:  false,
			Message: "Failed to insert sales data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(sales.AddSalesResDto{
		Status:  true,
		Message: "Added successfully",
	})
}
