package commonApis

import (
	"tbvAssistant/database"
	commonApis "tbvAssistant/dto/admin/commonApis"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary edit customer
// @Description edit customer
// @Tags commonApis
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param customer body commonApis.EditCustomerReqDto true "Update customer"
// @Produce json
// @Success 200 {object} commonApis.EditCustomerResDto
// @Router /customerAdmin/common/edit-customer [put]
func EditCustomer(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("customer")
		data         commonApis.EditCustomerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(commonApis.EditCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{"_id": data.CustomerId}
	var userData entity.VeryUserEntity
	err = database.GetCollection("customer").FindOne(ctx, filter).Decode(&userData)
	if err != nil {
		return c.Status(500).JSON(commonApis.EditCustomerResDto{
			Status:  false,
			Message: "Failed to get customer data: " + err.Error(),
		})
	}

	update := bson.M{
		"$set": bson.M{
			"firstName": data.FirstName,
			"lastName":  data.LastName,
			"address":   data.Address,
			"updatedAt": time.Now().UTC(),
		},
	}

	updateRes, err := customerColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.EditCustomerResDto{
			Status:  false,
			Message: "faield to update customer",
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(commonApis.EditCustomerResDto{
			Status:  false,
			Message: "customer not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(commonApis.EditCustomerResDto{
		Status:  true,
		Message: "customer updated successfully",
	})
}
