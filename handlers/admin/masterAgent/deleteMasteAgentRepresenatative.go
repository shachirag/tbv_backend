package masterAgent

import (
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/masterAgent"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary delete master agent represenatative
// @Description delete master agent represenatative
// @Tags admin
// @Accept json
//
// @Param Authorization header	string true	"Authentication header"
// @Param admin body masterAgent.DeleteMasterAgentRepReqDto true "Update data of Incident"
// @Produce json
// @Success 200 {object} masterAgent.AddMasterAgentRepResDto
// @Router /admin/masterAgents/delete-masterAgent-representative [delete]
func DeleteMasterAgentRepresentative(c *fiber.Ctx) error {
	var (
		userColl = database.GetCollection("user")
		data     masterAgent.DeleteMasterAgentRepReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"_id": data.MasterAgentRepresentativeId,
	}

	repUpdate := bson.M{
		"$set": bson.M{
			"status.isDeleted": true,
		},
	}

	_, err = userColl.UpdateOne(ctx, filter, repUpdate)
	if err != nil {
		return c.Status(500).JSON(masterAgent.AddMasterAgentRepResDto{
			Status:  false,
			Message: "Failed to delete agent representative data: " + err.Error(),
		})
	}

	return c.Status(200).JSON(masterAgent.AddMasterAgentRepResDto{
		Status:  true,
		Message: "Master Agent representative delete successfully.",
	})

}
