package incidentsHandlers

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"tbvAssistant/database"
	incident "tbvAssistant/dto/admin/incidents"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary export incidents
// @Description export incidents
// @Tags admin
// @Accept multipart/form-data
// @Param Authorization header string true "Authentication header"
// @Produce json
// @Success 200 {object} incident.ExportIncidentResDto
// @Router /admin/incidents/export-incidents [get]
func ExportIncidents(c *fiber.Ctx) error {
	incidentColl := database.GetCollection("incident")

	var incidents []entity.IncidentEntity
	cursor, err := incidentColl.Find(ctx, bson.M{"isDeleted": false})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "failed to get incidents",
		})
	}

	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var incidentData entity.IncidentEntity
		if err := cursor.Decode(&incidentData); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
				Status:  false,
				Message: "failed to decode incidents",
			})
		}
		incidents = append(incidents, incidentData)
	}

	fileBuffer, err := createExcelFile(incidents)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "failed to create excel file" + err.Error(),
		})
	}

	fileName := "excelFile.xlsx"
	if err := os.WriteFile(fileName, fileBuffer.Bytes(), 0644); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "Failed to save Excel file",
		})
	}

	file, err := os.Open(fileName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "Failed to open excel file",
		})
	}
	defer file.Close()

	exportTime := time.Now().UTC()
	id := primitive.NewObjectID()
	fileName = fmt.Sprintf("exportFile/%v-incidents-%s.xlsx", id.Hex(), exportTime)

	csvPath, err := utils.UploadToS3(fileName, file)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "Failed to upload to S3",
		})
	}

	return c.Status(fiber.StatusOK).JSON(incident.ExportIncidentResDto{
		Status:       true,
		Message:      "Incidents Exported Successfully",
		ExportedFile: csvPath,
	})
}

func createExcelFile(incidents []entity.IncidentEntity) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheetName := "Sheet1"
	f.NewSheet(sheetName)

	if len(incidents) == 0 {
		return nil, fmt.Errorf("no incidents to export")
	}

	headers := []string{"Type", "Brand", "Phone", "Esn", "Sim", "Short Desc", "Long Desc", "Date", "Paste Screenshots", "Upload Media"}
	for i, header := range headers {
		cell := fmt.Sprintf("%s1", columnNumberToName(i+1))
		f.SetCellValue(sheetName, cell, header)
	}

	maxWidths := make([]int, len(headers))
	for i, header := range headers {
		maxWidths[i] = len(header) + 2
	}

	for row, incident := range incidents {
		values := []string{
			incident.Type,
			incident.Brand,
			incident.Number,
			incident.Esn,
			incident.Sim,
			incident.ShortDescription,
			incident.LongDescription,
			incident.CreatedAt.Format(time.DateOnly),
			strings.Join(incident.PasteScreenshots, ","),
			strings.Join(incident.UploadMedia, ","),
		}

		for col, value := range values {
			cell := fmt.Sprintf("%s%d", columnNumberToName(col+1), row+2)
			f.SetCellValue(sheetName, cell, value)
			if len(value)+2 > maxWidths[col] {
				maxWidths[col] = len(value) + 2
			}
		}
	}

	for i, width := range maxWidths {
		if width > 255 {
			width = 255
		}
		err := f.SetColWidth(sheetName, columnNumberToName(i+1), columnNumberToName(i+1), float64(width))
		if err != nil {
			return nil, err
		}
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}

	return &buf, nil
}

func columnNumberToName(n int) string {
	result := ""
	for n > 0 {
		n--
		result = string(rune('A'+n%26)) + result
		n /= 26
	}
	return result
}
