package incidentHandlers

import (
	"tbvAssistant/database"
	incident "tbvAssistant/dto/customer/incident"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary DeleteIncident
// @Description DeleteIncident
// @Tags customer
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param incidentId query string true "incidentId"
// @Produce json
// @Success 200 {object} incident.DeleteIncidentResDto
// @Router /customer/incidents/delete-incident [delete]
func DeleteIncident(c *fiber.Ctx) error {
	var (
		incidentColl = database.GetCollection("incident")
	)

	incidentId := c.Query("incidentId", "")
	middlewareData := middleware.GetMiddlewareData(c)

	incidentObjId, err := primitive.ObjectIDFromHex(incidentId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
			Status:  false,
			Message: "Failed to convert storeId to ObjectId",
		})
	}

	incidentFilter := bson.M{
		"_id": incidentObjId,
	}

	if middlewareData.Role == "storeAssociate" {
		var incidentData entity.IncidentEntity
		err = database.GetCollection("incident").FindOne(ctx, incidentFilter).Decode(&incidentData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.DeleteIncidentResDto{
				Status:  false,
				Message: "Failed to fetch incident: " + err.Error(),
			})
		}

		if incidentData.UserId != middlewareData.Id {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.DeleteIncidentResDto{
				Status:  false,
				Message: "You cannot delete this incident because you did not create it.",
			})
		}
	}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := incidentColl.UpdateOne(ctx, incidentFilter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.DeleteIncidentResDto{
			Status:  false,
			Message: "Failed to delete incident: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.DeleteIncidentResDto{
			Status:  false,
			Message: "incident not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(incident.DeleteIncidentResDto{
		Status:  true,
		Message: "Incident deleted successfully",
	})
}
