package websiteUsersHandlers

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"tbvAssistant/database"
	websiteUsers "tbvAssistant/dto/admin/websiteUsers"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// @Summary add new user
// @Description add new user
// @Tags admin
// @Accept application/json
// @Param admin body websiteUsers.AddUserReqDto true "insert data into database"
// @Param profileImage formData file false "customer profile image"
// @Produce json
// @Success 200 {object} websiteUsers.AddUserResDto
// @Router /admin/websiteUsers/add-user [post]
func AddUser(c *fiber.Ctx) error {

	var (
		customerColl = database.GetCollection("user")
		data         websiteUsers.AddUserReqDto
		customer     entity.UserEntity
		userImage    string
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(websiteUsers.AddUserResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	password := make([]byte, 8)

	for i := range password {
		password[i] = charset[rand.Intn(len(charset))]
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddUserResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	filter := bson.M{
		"email": smallEmail,
	}

	exists, err := customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(websiteUsers.AddUserResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(websiteUsers.AddUserResDto{
			Status:  false,
			Message: "Email is already in use",
		})
	}

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddUserResDto{
			Status:  false,
			Message: "Failed to get multipart form: " + err.Error(),
		})
	}

	var store entity.StoreEntity
	if data.StoreId != nil {
		storeColl := database.GetCollection("store")
		err = storeColl.FindOne(ctx, bson.M{"_id": data.StoreId}).Decode(&store)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(websiteUsers.AddUserResDto{
					Status:  false,
					Message: "store not found",
				})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddUserResDto{
				Status:  false,
				Message: "Failed to fetch store from MongoDB: " + err.Error(),
			})
		}
	}

	imageFiles := form.File["profileImage"]

	for _, formFile := range imageFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(websiteUsers.AddUserResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("customer/%v-profilepic%s", id.Hex(), formFile.Filename)

		userProfileImage, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddUserResDto{
				Status:  false,
				Message: "Failed to upload securityGuardImage to S3: " + err.Error(),
			})
		}

		userImage = userProfileImage
	}

	var sheets = []websiteUsers.SheetsReqDto{}
	err = json.Unmarshal([]byte(data.Sheets), &sheets)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(websiteUsers.AddUserResDto{
			Status:  false,
			Message: "Error reading sheets: " + err.Error(),
		})
	}

	// sheetEntities := ConvertSheetsForPermissions(&sheets)

	id := primitive.NewObjectID().Hex()
	customer = entity.UserEntity{
		Id: id,
		// Permissions: entity.Permissions{
		// 	IncidentExport: data.IncidentExport,
		// 	Calculator: entity.Calculator{
		// 		Calculator: data.Calculator,
		// 		Sheets:     sheetEntities,
		// 	},
		// },
		IsDeleted:        false,
		FirstName:        data.FirstName,
		LastName:         data.LastName,
		Email:            smallEmail,
		Number:           data.Number,
		// Role:             "sales_member",
		Position:         data.Position,
		SalesPermissions: data.SalesPermissions,
		PostionShortName: data.PositionShortName,
		Store: &entity.Store{
			Id:        store.Id,
			StoreName: store.StoreName,
		},
		ZipCode:   data.ZipCode,
		TspId:     data.TspId,
		Image:     userImage,
		Password:  string(hashedPassword),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	_, err = customerColl.InsertOne(ctx, customer)
	if err != nil {
		return c.Status(500).JSON(websiteUsers.AddUserResDto{
			Status:  false,
			Message: "Failed to insert user data: " + err.Error(),
		})
	}

	// err = utils.SendUserPasswordEmail(smallEmail, data.FirstName+" "+data.LastName, string(password))
	// if err != nil {
	// 	return c.Status(500).JSON(websiteUsers.AddUserResDto{
	// 		Status:  false,
	// 		Message: "Internal server error, while sending email: " + err.Error(),
	// 	})
	// }

	return c.Status(200).JSON(websiteUsers.AddUserResDto{
		Status:  true,
		Message: "User Inserted",
	})
}

func ConvertSheetsForPermissions(sheets *[]websiteUsers.SheetsReqDto) *[]entity.SheetsData {
	entities := []entity.SheetsData{}

	for _, sheet := range *sheets {
		entity := entity.SheetsData{
			SheetNumber: sheet.SheetNumber,
			SheetId:     sheet.SheetId,
		}

		entities = append(entities, entity)
	}
	return &entities
}
