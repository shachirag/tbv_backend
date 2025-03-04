package sales

import (
	"errors"
	"tbvAssistant/database"
	sales "tbvAssistant/dto/customer/sales"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"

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

	filter := bson.M{"saleId": saleId}

	if middlewareData.Role == "storeAssociate" {
		var incidentData entity.SalesEntity
		err := database.GetCollection("sale").FindOne(ctx, filter).Decode(&incidentData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(sales.DeleteSaleResDto{
				Status:  false,
				Message: "Failed to fetch sale: " + err.Error(),
			})
		}

		if incidentData.User.Id != middlewareData.Id {
			return c.Status(fiber.StatusInternalServerError).JSON(sales.DeleteSaleResDto{
				Status:  false,
				Message: "You cannot delete this sale because you did not create it.",
			})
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
