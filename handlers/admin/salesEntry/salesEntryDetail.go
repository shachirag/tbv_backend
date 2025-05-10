package salesEntry

import (
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"

	"tbvAssistant/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch sales entry detail
// @Description Fetch sales entry detail
// @Tags admin
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param salesEntryId query string true "salesEntryId"
// @Produce json
// @Success 200 {object} salesentry.GetSalesEntryDetails
// @Router /admin/salesEntry/detail [get]
func FetchSalesEntryById(c *fiber.Ctx) error {

	salesEntryId := c.Query("salesEntryId", "")
	if salesEntryId == "" {
		return c.Status(fiber.StatusNotFound).JSON(salesentry.GetSalesEntryDetails{
			Status:  false,
			Message: "salesEntryId is mandatory",
		})
	}

	salesEntryObjId, err := primitive.ObjectIDFromHex(salesEntryId)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(salesentry.GetSalesEntryDetails{
			Status:  false,
			Message: "failed to covert object Id",
		})
	}

	var salesEntryIdData entity.SalesEntryEntity

	salesEntryIdColl := database.GetCollection("salesEntry")

	err = salesEntryIdColl.FindOne(ctx, bson.M{"_id": salesEntryObjId}).Decode(&salesEntryIdData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(salesentry.GetSalesEntryDetails{
				Status:  false,
				Message: "salesEntry not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(salesentry.GetSalesEntryDetails{
			Status:  false,
			Message: "Failed to fetch salesEntry from MongoDB: " + err.Error(),
		})
	}

	detailResponse := salesentry.SalesEntryDetailResponse{
		Type: salesEntryIdData.Type,
	}

	switch salesEntryIdData.Type {
	case "Plan":
		if salesEntryIdData.Plan != nil {
			detailResponse.Plan = &salesentry.PlanDetailResDto{
				Name:      salesEntryIdData.Plan.Name,
				Code:      salesEntryIdData.Plan.Code,
				Value:     salesEntryIdData.Plan.Value,
				Type:      salesEntryIdData.Plan.Type,
				StartDate: salesEntryIdData.Plan.StartDate,
				EndDate:   salesEntryIdData.Plan.EndDate,
			}
		}
	case "Model/SKU":
		if salesEntryIdData.ModelSku != nil {
			detailResponse.ModelSku = &salesentry.ModelSkuDetailResDto{
				CommonName: salesEntryIdData.ModelSku.CommonName,
				Name:       salesEntryIdData.ModelSku.Name,
				Sku:        salesEntryIdData.ModelSku.Sku,
				Upc:        salesEntryIdData.ModelSku.Upc,
				ProductId:  salesEntryIdData.ModelSku.ProductId,
				SrpCost:    salesEntryIdData.ModelSku.SrpCost,
				Kitt:       salesEntryIdData.ModelSku.Kitt,
				Type:       salesEntryIdData.ModelSku.Type,
				StartDate:  salesEntryIdData.ModelSku.StartDate,
				EndDate:    salesEntryIdData.ModelSku.EndDate,
			}
		}
	case "Carrier":
		if salesEntryIdData.Career != nil {
			detailResponse.Career = &salesentry.CareerDetailResDto{
				PlanDropDown: salesEntryIdData.Career.PlanDropDown,
			}
		}
	case "Port":
		if salesEntryIdData.Port != nil {
			detailResponse.Port = &salesentry.PortDetailResDto{
				Name:      salesEntryIdData.Port.Name,
				Type:      salesEntryIdData.Port.Type,
				StartDate: salesEntryIdData.Port.StartDate,
				EndDate:   salesEntryIdData.Port.EndDate,
			}
		}
	}

	return c.Status(fiber.StatusOK).JSON(salesentry.GetSalesEntryDetails{
		Status:  true,
		Message: "Sales entry data retrieved successfully",
		Data:    detailResponse,
	})
}
