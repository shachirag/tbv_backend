package sales

import (
	"bytes"
	"fmt"
	"os"
	"sort"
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

func ExportSaleByStore(c *fiber.Ctx) error {
	storeId := c.Query("storeId")
	if storeId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "storeId is required",
		})
	}

	storeObjectID, err := primitive.ObjectIDFromHex(storeId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "Invalid storeId format",
		})
	}

	incidentColl := database.GetCollection("sale")

	var incidents []entity.SalesEntity
	filter := bson.M{"store.id": storeObjectID}
	cursor, err := incidentColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "failed to get sale " + err.Error(),
		})
	}

	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var incidentData entity.SalesEntity
		if err := cursor.Decode(&incidentData); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
				Status:  false,
				Message: "failed to decode sales",
			})
		}
		incidents = append(incidents, incidentData)
	}

	fileBuffer, err := createExcelFileByStore(incidents)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "failed to create excel file: " + err.Error(),
		})
	}

	fileName := "user_sales.xlsx"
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
	fileName = fmt.Sprintf("exportFile/%v-store-%s.xlsx", id.Hex(), exportTime)

	csvPath, err := utils.UploadToS3(fileName, file)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(incident.ExportIncidentResDto{
			Status:  false,
			Message: "Failed to upload to S3",
		})
	}

	return c.Status(fiber.StatusOK).JSON(incident.ExportIncidentResDto{
		Status:       true,
		Message:      "Sales Exported Successfully",
		ExportedFile: csvPath,
	})
}

func createExcelFileByStore(incidents []entity.SalesEntity) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheetName := "Sheet1"
	f.NewSheet(sheetName)

	if len(incidents) == 0 {
		return nil, fmt.Errorf("no incidents to export")
	}

	headers := []string{"customerFirstName", "customerLastName", "customerEmail", "customerAddress", "displayDate", "lineNumber", "plan", "phoneNumber", "modelSku", "imei", "sim", "carrier", "port", "today", "monthly", "pin", "notes", "vpOrderNumber", "idVeriff", "autoPay", "saleType"}
	for i, header := range headers {
		cell := fmt.Sprintf("%s1", columnNumberToName(i+1))
		f.SetCellValue(sheetName, cell, header)
	}

	boldStyle, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 12.00}})
	if err != nil {
		return nil, err
	}

	// Apply bold style to headers
	for i, header := range headers {
		cell := fmt.Sprintf("%s1", columnNumberToName(i+1))
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, boldStyle)
	}

	maxWidths := make([]int, len(headers))
	for i, header := range headers {
		maxWidths[i] = len(header) + 2
	}

	// Group incidents by SaleId
	groupedIncidents := make(map[string][]entity.SalesEntity)
	for _, incident := range incidents {
		groupedIncidents[incident.SaleId] = append(groupedIncidents[incident.SaleId], incident)
	}

	row := 2

	for _, customerIncidents := range groupedIncidents {
		sort.Slice(customerIncidents, func(i, j int) bool {
			return customerIncidents[i].Line < customerIncidents[j].Line
		})
		var firstIncident *entity.SalesEntity
		for i, incident := range customerIncidents {
			if i == 0 {
				firstIncident = &incident
			}

			customerFirstName := firstIncident.Customer.FirstName
			customerLastName := firstIncident.Customer.LastName
			customerEmail := firstIncident.Customer.Email
			customerAddress := firstIncident.Customer.Address
			displayDate := firstIncident.DisplayedDate.Format("01/02/2006")

			saleType := "activation"
			if incident.Type == "addALine" {
				saleType = "line"
			}
			values := []string{
				func() string {
					if i == 0 {
						return customerFirstName
					}
					return ""
				}(),
				func() string {
					if i == 0 {
						return customerLastName
					}
					return ""
				}(),
				func() string {
					if i == 0 {
						return customerEmail
					}
					return ""
				}(),
				func() string {
					if i == 0 {
						return customerAddress
					}
					return ""
				}(),
				func() string {
					if i == 0 {
						return displayDate
					}
					return ""
				}(),
				fmt.Sprintf("%d", incident.Line),
				incident.Plan.Name,
				incident.Number,
				// incident.Protection,
				incident.ModelSku.CommonName,
				fmt.Sprintf("%d", incident.Imei),
				fmt.Sprintf("%d", incident.Sim),
				incident.Career.Name,
				incident.Port.Name,
				fmt.Sprintf("%.2f", incident.Today),
				fmt.Sprintf("%.2f", incident.Monthly),
				*incident.Pins,
				*incident.Notes,
				fmt.Sprintf("%d", incident.VpOrderNumber),
				func() string {
					if incident.IdVerify {
						return "Yes"
					}
					return "No"
				}(),
				func() string {
					if incident.Autopay {
						return "Yes"
					}
					return "No"
				}(),
				saleType,
			}

			// Write values to the Excel sheet for this row
			for col, value := range values {
				cell := fmt.Sprintf("%s%d", columnNumberToName(col+1), row)
				f.SetCellValue(sheetName, cell, value)
				if len(value)+2 > maxWidths[col] {
					maxWidths[col] = len(value) + 2
				}
			}

			row++
		}

		// Merge customer info cells after writing all the rows for this SaleId group
		firstRow := row - len(customerIncidents)
		f.MergeCell(sheetName, fmt.Sprintf("A%d", firstRow), fmt.Sprintf("A%d", row-1)) // CustomerFirstName
		f.MergeCell(sheetName, fmt.Sprintf("B%d", firstRow), fmt.Sprintf("B%d", row-1)) // CustomerLastName
		f.MergeCell(sheetName, fmt.Sprintf("C%d", firstRow), fmt.Sprintf("C%d", row-1)) // CustomerEmail
		f.MergeCell(sheetName, fmt.Sprintf("D%d", firstRow), fmt.Sprintf("D%d", row-1)) // CustomerAddress
		f.MergeCell(sheetName, fmt.Sprintf("E%d", firstRow), fmt.Sprintf("E%d", row-1)) // DisplayDate
	}

	// Set column widths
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
