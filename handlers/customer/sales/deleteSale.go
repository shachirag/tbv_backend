package sales

import (
	"errors"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Delete sale
// @Description Delete sale
// @Tags customer
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param saleId query string true "saleId"
// @Produce json
// @Success 200 {object} sales.DeleteSaleResDto
// @Router /customer/sales/delete-sale [post]
func DeleteSale(c *fiber.Ctx) error {

	var (
		saleColl = database.GetCollection("sale")
		saleId   = c.Query("saleId", "")
	)

	middlewareData := middleware.GetMiddlewareData(c)

	var userData entity.VeryUserEntity
	userColl := database.GetCollection("user")
	err := userColl.FindOne(ctx, bson.M{"_id": middlewareData.Id}).Decode(&userData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.DeleteSaleResDto{
			Status:  false,
			Message: "Failed to fetch user from MongoDB: " + err.Error(),
		})
	}

	isDeleteOwnSub := false
	isDeleteOwnSub24hr := false
	if userData.Permissions != nil {
		for _, permission := range *userData.Permissions {
			if permission.Tool == "salesEntry" {
				for _, entity := range permission.Permissions {
					if entity.SubPermissions != nil {
						for _, subPermissions := range *entity.SubPermissions {
							if subPermissions.Tag == "deleteOwnSub" {
								isDeleteOwnSub = true
							}
							if subPermissions.Tag == "deleteOwnSub24hr" {
								isDeleteOwnSub24hr = true
							}
						}
					}
				}
			}
		}
	}

	filter := bson.M{"saleId": saleId}

	var salesData entity.SalesEntity
	err = database.GetCollection("sale").FindOne(ctx, filter).Decode(&salesData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.DeleteSaleResDto{
			Status:  false,
			Message: "Failed to fetch sale: " + err.Error(),
		})
	}

	if isDeleteOwnSub || isDeleteOwnSub24hr {
		if salesData.User.Id != middlewareData.Id {
			return c.Status(fiber.StatusForbidden).JSON(sales.DeleteSaleResDto{
				Status:  false,
				Message: "You do not have permission to delete this sale.",
			})
		}

		if isDeleteOwnSub24hr {
			twentyFourHoursAgo := time.Now().UTC().Add(-24 * time.Hour)
			if salesData.CreatedAt.Before(twentyFourHoursAgo) {
				return c.Status(fiber.StatusForbidden).JSON(sales.DeleteSaleResDto{
					Status:  false,
					Message: "You cannot delete this sale. 24 hours have passed since its creation.",
				})
			}
		}
	}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
		},
	}

	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.DeleteSaleResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		updateRes, err := saleColl.UpdateMany(sessCtx, filter, update)
		if err != nil {
			return nil, errors.New("failed to delete sale")
		}

		if updateRes.MatchedCount == 0 {
			return nil, errors.New("sale not found")
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(sales.DeleteSaleResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(sales.DeleteSaleResDto{
		Status:  true,
		Message: "Deleted successfully",
	})
}
