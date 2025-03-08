package dealer

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"tbvAssistant/database"
	"tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"
	"tbvAssistant/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary send Email link
// @Description send Email link
// @Tags admin
// @Accept json
// @Param Authorization header string true "Authentication header"
// @Param admin body dealer.SendEmailDealerReqDto true "dealer"
// @Produce json
// @Success 200 {object} dealer.SendEmailDealerResDto
// @Router /customerAdmin/common/send-email-link-md [post]
func SendEmailLinkDealerAndMasterAgent(c *fiber.Ctx) error {
	var data dealer.SendEmailDealerReqDto

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: "Error parsing request body: " + err.Error(),
		})
	}

	var user entity.VeryUserEntity
	err = database.GetCollection("user").FindOne(ctx, bson.M{"_id": data.Id}).Decode(&user)
	if err != nil {
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: "failed to get dealer: " + err.Error(),
		})
	}

	email := ""
	if user.Dealer != nil {
		email = user.Dealer.ContactEmails[0]
	}

	var store entity.VeryNewStoreEntity
	if user.Dealer != nil && len(user.Dealer.Stores) > 0 {
		firstStoreId := user.Dealer.Stores[0]
		err = database.GetCollection("store").FindOne(ctx, bson.M{"_id": firstStoreId}).Decode(&store)
		if err != nil {
			return c.Status(500).JSON(dealer.SendEmailDealerResDto{
				Status:  false,
				Message: "failed to get store: " + err.Error(),
			})
		}
	}

	// tspIDBytes := []byte(strconv.FormatInt(store.TspId, 10))
	encodedEmail := base64.StdEncoding.EncodeToString([]byte(email))
	encodedRole := base64.StdEncoding.EncodeToString([]byte("dealer"))
	encodedMainStore := base64.StdEncoding.EncodeToString([]byte(store.TspId))

	expirationTimestamp := time.Now().UTC().Add(7 * 24 * time.Hour).Unix()
	encodedExpiration := base64.StdEncoding.EncodeToString([]byte(strconv.FormatInt(expirationTimestamp, 10)))
	tokenId := base64.StdEncoding.EncodeToString([]byte(primitive.NewObjectID().Hex()))

	emailLink := fmt.Sprintf("%s?email=%s&role=%s&mainTspId=%s&exp=%s&tokenId=%s",
		os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole, encodedMainStore, encodedExpiration, tokenId)

	fmt.Println(tokenId)

	// sendErr := utils.SendInvitationUrlEmail(email, emailLink)
	// if sendErr != nil {
	// 	return c.Status(500).JSON(dealer.SendEmailDealerResDto{
	// 		Status:  false,
	// 		Message: "Internal server error, while sending email: " + sendErr.Error(),
	// 	})
	// }

	_, sendErr := utils.SendEmail(email, emailLink)
	if sendErr != nil {
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + sendErr.Error(),
		})
	}

	return c.Status(200).JSON(dealer.SendEmailDealerResDto{
		Status:  true,
		Message: "Successfully sent email.",
		Url:     emailLink,
	})
}
