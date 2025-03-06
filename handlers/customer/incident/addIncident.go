package incidentHandlers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"tbvAssistant/database"
	incident "tbvAssistant/dto/customer/incident"
	"tbvAssistant/dto/middleware"
	"tbvAssistant/entity"
	"tbvAssistant/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

// @Summary Add Incident
// @Tags customer
// @Description Add Incident
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param customer body incident.AddIncidentReqDto true "add fitnessCenter"
// @Param uploadMedias formData []file false "uploadMedias"
// @Param pasteScreenShots formData []file false "pasteScreenShots"
// @Produce json
// @Success 200 {object} incident.AddIncidentResDto
// @Router /customer/incidents/add-incident [post]
func AddIncident(c *fiber.Ctx) error {

	var (
		incidentColl = database.GetCollection("incident")
		data         incident.AddIncidentReqDto
		incidentData entity.IncidentEntity
	)

	middlewareData := middleware.GetMiddlewareData(c)

	dataStr := c.FormValue("data")
	dataBytes := []byte(dataStr)

	err := json.Unmarshal(dataBytes, &data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.AddIncidentResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if data.StoreId == nil {
		return c.Status(fiber.StatusForbidden).JSON(incident.AddIncidentResDto{
			Status:  false,
			Message: "You cannot add an incident to this store because you are not part of it.",
		})
	}

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.AddIncidentResDto{
			Status:  false,
			Message: "Failed to get multipart form: " + err.Error(),
		})
	}

	uploadMediaFormFiles := form.File["uploadMedia"]

	pasteScreenshotsFormFiles := form.File["pasteScreenshots"]

	currentCount, err := incidentColl.CountDocuments(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.AddIncidentResDto{
			Status:  false,
			Message: "Failed to count documents in service collection: " + err.Error(),
		})
	}

	incidentId := fmt.Sprintf("%06d", currentCount+1)

	incidentObjectId := primitive.NewObjectID()
	incidentData = entity.IncidentEntity{
		Id:               incidentObjectId,
		Brand:            data.Brand,
		Number:           data.Number,
		StoreId:          *data.StoreId,
		UserId:           middlewareData.Id,
		Type:             data.Type,
		Esn:              data.Esn,
		Sim:              data.Sim,
		IsDeleted:        false,
		IncidentId:       incidentId,
		ShortDescription: data.ShortDescription,
		LongDescription:  data.LongDescription,
		UpdatedAt:        time.Now().UTC(),
		CreatedAt:        time.Now().UTC(),
	}

	for _, formFile := range uploadMediaFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(incident.AddIncidentResDto{
				Status:  false,
				Message: "Failed to upload uploadMedias to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("uploadMedia/%v-documents-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.AddIncidentResDto{
				Status:  false,
				Message: "Failed to upload uploadMedia to S3: " + err.Error(),
			})
		}

		incidentData.UploadMedia = append(incidentData.UploadMedia, imageURL)
	}

	for _, formFile := range pasteScreenshotsFormFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(incident.AddIncidentResDto{
				Status:  false,
				Message: "Failed to upload pasteScreenshots to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("pasteScreenshots/%v-documents-%s", id.Hex(), formFile.Filename)

		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.AddIncidentResDto{
				Status:  false,
				Message: "Failed to upload pasteScreenshots to S3: " + err.Error(),
			})
		}

		incidentData.PasteScreenshots = append(incidentData.PasteScreenshots, imageURL)
	}

	_, err = incidentColl.InsertOne(ctx, incidentData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.AddIncidentResDto{
			Status:  false,
			Message: "Failed to insert security guard data into MongoDB: " + err.Error(),
		})
	}

	fitnessRes := incident.AddIncidentResDto{
		Status:     true,
		Message:    "Incident added successfully",
		IncidentId: incidentObjectId,
	}
	return c.Status(fiber.StatusOK).JSON(fitnessRes)
}
