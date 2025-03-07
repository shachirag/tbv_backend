package incidentsHandlers

import (
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Update incident
// @Description Update incident
// @Tags admin
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body incident.UpdateIncidentReqDto true "Update data of Incident"
// @Param incidentId query string true "incidentId"
// @Produce json
// @Success 200 {object} incident.UpdateIncidentResDto
// @Router /admin/incidents/update-incident [put]
func UpdateIncident(c *fiber.Ctx) error {

	var (
		incidentColl = database.GetCollection("incident")
		data         incident.UpdateIncidentReqDto
	)

	middlewareData := middleware.GetMiddlewareData(c)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	incidentId := c.Query("incidentId", "")
	if incidentId == "" {
		return c.Status(fiber.StatusNotFound).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "incidentId is mandatory",
		})
	}

	id, err := primitive.ObjectIDFromHex(incidentId)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "incidentId is mandatory",
		})
	}

	var userData entity.VeryUserEntity
	userColl := database.GetCollection("user")
	err = userColl.FindOne(ctx, bson.M{"_id": middlewareData.Id}).Decode(&userData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsDetails{
			Status:  false,
			Message: "Failed to fetch user from MongoDB: " + err.Error(),
		})
	}

	isUpdateOwnSub := false
	isUpdateOwnSub24hr := false
	if userData.Permissions != nil {
		for _, permission := range *userData.Permissions {
			if permission.Tool == "incidentReports" {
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

	filter := bson.M{"_id": id}

	var incidentData entity.IncidentEntity
	err = database.GetCollection("incident").FindOne(ctx, filter).Decode(&incidentData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.GetIncidentsPaginationRes{
			Status:  false,
			Message: "Failed to fetch incident: " + err.Error(),
		})
	}

	if isUpdateOwnSub || isUpdateOwnSub24hr {
		if incidentData.UserId != middlewareData.Id {
			return c.Status(fiber.StatusForbidden).JSON(incident.GetIncidentsPaginationRes{
				Status:  false,
				Message: "You do not have permission to edit this incident.",
			})
		}

		if isUpdateOwnSub24hr {
			twentyFourHoursAgo := time.Now().Add(-24 * time.Hour)
			if incidentData.CreatedAt.Before(twentyFourHoursAgo) {
				return c.Status(fiber.StatusForbidden).JSON(incident.GetIncidentsPaginationRes{
					Status:  false,
					Message: "You cannot edit this incident. 24 hours have passed since its creation.",
				})
			}
		}
	}

	update := bson.M{
		"$set": bson.M{
			"brand":            data.Brand,
			"number":           data.Number,
			"type":             data.Type,
			"esn":              data.Esn,
			"sim":              data.Sim,
			"longDescription":  data.LongDescription,
			"shortDescription": data.ShortDescription,
		},
	}

	updateRes, err := incidentColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "Failed to update incident data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(incident.UpdateIncidentResDto{
			Status:  false,
			Message: "incident not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(incident.UpdateIncidentResDto{
		Status:  true,
		Message: "Incident updated successfully",
	})
}
