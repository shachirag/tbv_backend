package dealer

// import (
// 	"tbvAssistant/database"
// 	dealer "tbvAssistant/dto/admin/dealer"
// 	"tbvAssistant/entity"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// // @Summary Fetch dealer listings
// // @Description Fetch dealer listings
// // @Tags admin
// // @Accept application/json
// // @Param dealerId query string true "dealerId"
// // @Param listingType query string true "listingType"
// // @Produce json
// // @Success 200 {object} dealer.GetDistrictManagerRes
// // @Router /admin/dealer/get-all-listings [get]
// func FetchDealerTabListing(c *fiber.Ctx) error {
// 	userColl := database.GetCollection("user")
// 	storeColl := database.GetCollection("store")
// 	dealerId := c.Query("dealerId", "")
// 	listingType := c.Query("listingType", "")

// 	dealerObjId, err := primitive.ObjectIDFromHex(dealerId)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(dealer.GetDistrictManagerRes{
// 			Status:  false,
// 			Message: "Invalid dealer ID format",
// 		})
// 	}

// 	storeFilter := bson.M{
// 		"dealer.id": dealerObjId,
// 		"isDeleted": false,
// 	}

// 	var storeData entity.VeryNewStoreEntity
// 	err = storeColl.FindOne(ctx, storeFilter).Decode(&storeData)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetDistrictManagerRes{
// 			Status:  false,
// 			Message: "Failed to fetch stores: " + err.Error(),
// 		})
// 	}



// 	if len(usersRes) == 0 {
// 		return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictManagerRes{
// 			Status:  true,
// 			Message: "No data found",
// 			DataRes: []dealer.DistrictManagerRes{},
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(dealer.GetDistrictManagerRes{
// 		Status:  true,
// 		Message: "Users fetched successfully",
// 		DataRes: usersRes,
// 	})
// }
