package scripts

import (
	"fmt"
	"os"
	"strconv"
	"tbvAssistant/database"
	salesentry "tbvAssistant/dto/admin/salesEntry"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func NewImportStore(c *fiber.Ctx) error {
	userCollection := database.GetCollection("userss")
	storeCollection := database.GetCollection("storess")

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to parse form data: " + err.Error(),
		})
	}

	files := form.File["file"]
	if len(files) == 0 {
		return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "No file uploaded",
		})
	}

	filePath := fmt.Sprintf("%s/uploaded_store_excel.xlsx", os.TempDir())
	if err := c.SaveFile(files[0], filePath); err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to save uploaded file: " + err.Error(),
		})
	}

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to open Excel file: " + err.Error(),
		})
	}
	defer f.Close()

	rows, err := f.GetRows("Data Base")
	if err != nil {
		return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Failed to read rows from Excel file: " + err.Error(),
		})
	}

	if len(rows) < 2 {
		return c.Status(400).JSON(salesentry.AddPlanFromExcelResDto{
			Status:  false,
			Message: "Excel file is empty or has no data.",
		})
	}

	storeEntries := []interface{}{}

	for _, row := range rows[1:] {
		if len(row) < 5 {
			continue
		}

		getStringValue := func(index int) string {
			if len(row) > index {
				return row[index]
			}
			return ""
		}

		twsNumber := getStringValue(0)
		tspId := getStringValue(1)
		dealerName := getStringValue(4)
		businessName := getStringValue(5)
		contactNumber := getStringValue(6)
		businessAddress := getStringValue(7)
		businessCity := getStringValue(8)
		businessState := getStringValue(9)
		businessZipCode := getStringValue(10)
		storeEmail := getStringValue(11)
		masterAgentName := getStringValue(12)
		storeNumber := getStringValue(14)

		if len(businessZipCode) == 4 {
			businessZipCode = fmt.Sprintf("0%s", businessZipCode)
		}

		// Now you can send businessZipCode forward

		if tspId == "-" {
			tspId = "0"
		}

		tspIdInt, _ := strconv.ParseInt(tspId, 10, 64)

		dealerFirstName, dealerLastName := splitName(dealerName)
		masterAgentFirstName, masterAgentLastName := splitName(masterAgentName)
		dealerObjID := ensureUserEntry(userCollection, dealerFirstName, dealerLastName, storeEmail, contactNumber, "dealer")
		masterAgentObj := ensureUserEntry(userCollection, masterAgentFirstName, masterAgentLastName, storeEmail, contactNumber, "masterAgent")

		storePhoneNumber := ""
		if storeNumber == "-" {
			storePhoneNumber = contactNumber
		} else {
			storePhoneNumber = storeNumber
		}

		store := entity.VeryNewStoreEntity{
			Id:           primitive.NewObjectID(),
			TwsNumber:    twsNumber,
			TspId:        tspIdInt,
			BusinessName: businessName,
			Dealer: entity.VeryDealerStoreEntity{
				Id:        dealerObjID,
				FirstName: dealerFirstName,
				LastName:  dealerLastName,
			},
			MasterAgent: entity.VeryMasterAgentStoreEntity{
				Id:        masterAgentObj,
				FirstName: masterAgentFirstName,
				LastName:  masterAgentLastName,
			},
			StorePhoneNumber:    storePhoneNumber,
			StoreWhatsAppNumber: storePhoneNumber,
			StoreEmail:          storeEmail,
			DbaName:             "",
			StoreAddress: entity.Address{
				MainOfficeAddress: businessAddress,
				Address:           businessAddress,
				ZipCode:           businessZipCode,
				State:             businessState,
				City:              businessCity,
			},
			IsDeleted: false,
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}

		storeEntries = append(storeEntries, store)
	}

	if len(storeEntries) > 0 {
		_, err := storeCollection.InsertMany(ctx, storeEntries)
		if err != nil {
			return c.Status(500).JSON(salesentry.AddPlanFromExcelResDto{
				Status:  false,
				Message: "Failed to insert store data: " + err.Error(),
			})
		}
	}

	return c.JSON(salesentry.AddPlanFromExcelResDto{
		Status:  true,
		Message: "Successfully imported store data.",
	})
}

func ensureUserEntry(collection *mongo.Collection, firstName, lastName, email, phone, role string) primitive.ObjectID {
	var filter bson.M
	var update bson.M
	var getRoleShortName string
	var entityData entity.VeryUserEntity

	if role == "dealer" {
		filter = bson.M{"dealer.firstName": firstName, "dealer.lastName": lastName, "dealer.contactNumbers": phone, "dealer.contactEmails": primitive.Regex{Pattern: email, Options: "i"}, "role": role}
		getRoleShortName = "DLR"
		entityData.Login = entity.Login{
			Email:    "",
			Password: "",
		}
		entityData.Status = entity.Status{
			IsDeleted: false,
			IsBlocked: false,
			Registration: entity.Registration{
				IsRegistered: false,
			},
		}
		entityData.Role = role
		entityData.RoleShortName = getRoleShortName
		entityData.CreatedAt = time.Now().UTC()
		entityData.UpdatedAt = time.Now().UTC()
		entityData.Dealer = &entity.DealerRoleEntity{
			FirstName:      firstName,
			LastName:       lastName,
			Image:          "",
			ContactEmails:  []string{email},
			ContactNumbers: []string{phone},
			Address: entity.Address{
				MainOfficeAddress: "",
				Address:           "",
				City:              "",
				State:             "",
				ZipCode:           "",
			},
			MobileNumber: entity.MobileNumber{
				DialCode: "",
				Number:   "",
			},
		}
	} else {
		filter = bson.M{"masterAgent.firstName": firstName, "masterAgent.lastName": lastName, "role": role}
		getRoleShortName = "MA"
		entityData.Login = entity.Login{
			Email:    "",
			Password: "",
		}
		// objId, _ := primitive.ObjectIDFromHex("")
		registrationRequestStatus := "accepted"
		entityData.Role = role
		entityData.RoleShortName = getRoleShortName
		entityData.Status = entity.Status{
			IsDeleted: false,
			IsBlocked: false,
			Registration: entity.Registration{
				RegistrationRequestStatus: &registrationRequestStatus,
				IsRegistered:              true,
				RegistrationAcceptedBy: &entity.RegistrationAcceptedBy{
					// Id:   objId,
					Role: "admin",
				},
			},
		}

		emails := []string{}
		domain := ""
		address := ""
		// phones := []string{}
		if firstName == "ABMNUS" {
			emails = []string{"info@abmnus.com"}
			domain = "@abmnus.com"
			address = "2660 Park Ave  Bronx, NY 10451"
		} else if firstName == "" {
			emails = []string{"info@adnwirelss.com"}
			domain = "@adnwirelss.com"
			address = "3050 Post Oak Blvd, Ste 110 Houston, Tx 77056"
		} else {
			domain = ""
			emails = []string{}
			address = ""
		}

		entityData.Login = entity.Login{
			Email: emails[0],
		}

		entityData.CreatedAt = time.Now().UTC()
		entityData.UpdatedAt = time.Now().UTC()
		entityData.MasterAgent = &entity.MasterAgentRoleEntity{
			FirstName: firstName,
			LastName:  lastName,
			Domain:    domain,
			Image:     "",
			Address: entity.Address{
				MainOfficeAddress: "",
				Address:           address,
				City:              "",
				State:             "",
				ZipCode:           "",
			},
			MobileNumber: entity.MobileNumber{
				DialCode: "",
				Number:   "",
			},
		}
	}

	if entityData.Id == primitive.NilObjectID {
		entityData.Id = primitive.NewObjectID() // Assign a new unique _id if it's nil
	}

	// Check if the entry already exists
	var result entity.VeryUserEntity
	err := collection.FindOne(ctx, filter).Decode(&result)
	if err != nil && err != mongo.ErrNoDocuments {
		// Handle error other than no document found
		fmt.Println("Error finding existing document:", err)
		return primitive.NilObjectID
	}

	if err == mongo.ErrNoDocuments {
		// If no document is found, insert a new one
		_, err := collection.InsertOne(ctx, entityData)
		if err != nil {
			fmt.Println("Error inserting new document:", err)
			return primitive.NilObjectID
		}
	} else {
		// If the document exists, update the contact emails and numbers
		update = bson.M{
			"$addToSet": bson.M{
				"dealer.contactEmails":  email,
				"dealer.contactNumbers": phone,
			},
		}
		if role != "dealer" {
			update = bson.M{
				"$addToSet": bson.M{
					"masterAgent.contactEmails":  email,
					"masterAgent.contactNumbers": phone,
				},
			}
		}

		_, err := collection.UpdateOne(ctx, filter, update)
		if err != nil {
			fmt.Println("Error updating document:", err)
			return primitive.NilObjectID
		}
	}

	return result.Id
}
