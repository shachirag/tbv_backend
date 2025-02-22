package commonApis

import (
	"context"
	"tbvAssistant/database"
	dealer "tbvAssistant/dto/admin/dealer"
	"tbvAssistant/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch permissions
// @Description Fetch permissions based on role
// @Tags commonApis
// @Accept application/json
// @Param role query string false "role"
// @Produce json
// @Success 200 {object} dealer.GetPermissionsResDto
// @Router /customerAdmin/common/get-permissions [get]
func FetchPermissions(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	role := c.Query("role", "")

	var permissionsData entity.PermissionMiscEntity
	miscColl := database.GetCollection("misc")

	err := miscColl.FindOne(ctx, bson.M{"_id": "permissions"}).Decode(&permissionsData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dealer.GetPermissionsResDto{
			Status:  false,
			Message: "Failed to fetch permissions: " + err.Error(),
		})
	}

	permissionsResponse := mapPermissionsToResponse(role, permissionsData)

	return c.Status(fiber.StatusOK).JSON(dealer.GetPermissionsResDto{
		Status:  true,
		Message: "Data retrieved successfully",
		Data:    permissionsResponse,
	})
}

func mapPermissionsToResponse(role string, permissionsData entity.PermissionMiscEntity) dealer.PermissionsResponse {
	allPermissions := convertPermissions(permissionsData.Permissions)

	var defaultPermissions []dealer.AllPermission
	switch role {
	case "dealer":
		defaultPermissions = convertDefaultPermissions(permissionsData.DealerDefaultPermissions)
	case "masterAgent":
		defaultPermissions = convertDefaultPermissions(permissionsData.MasterAgentDefaultPermissions)
	case "districtManager":
		defaultPermissions = convertDefaultPermissions(permissionsData.DistrictManagerDefaultPermissions)
	case "storeManager":
		defaultPermissions = convertDefaultPermissions(permissionsData.StoreManagerDefaultPermissions)
	case "storeAssistantManager":
		defaultPermissions = convertDefaultPermissions(permissionsData.StoreAssociateManagerDefaultPermissions)
	case "storeAssociate":
		defaultPermissions = convertDefaultPermissions(permissionsData.StoreAssociateDefaultPermissions)
	case "operation":
		defaultPermissions = convertDefaultPermissions(permissionsData.OperationsDefaultPermissions)
	default:
		defaultPermissions = []dealer.AllPermission{}
	}

	return dealer.PermissionsResponse{
		AllPermissions:     allPermissions,
		DefaultPermissions: defaultPermissions,
	}
}

func convertPermissions(permissions []entity.AllPermission) []dealer.AllPermission {
	var converted []dealer.AllPermission
	for _, perm := range permissions {
		converted = append(converted, dealer.AllPermission{
			ToolName:    perm.ToolName,
			Tool:        perm.Tool,
			Permissions: convertPermissionsEntityPart(perm.Permissions),
		})
	}
	return converted
}

func convertDefaultPermissions(permissions *[]entity.AllPermission) []dealer.AllPermission {
	if permissions == nil {
		return []dealer.AllPermission{}
	}

	var converted []dealer.AllPermission
	for _, perm := range *permissions {
		converted = append(converted, dealer.AllPermission{
			ToolName:    perm.ToolName,
			Tool:        perm.Tool,
			Permissions: convertPermissionsEntityPart(perm.Permissions),
		})
	}
	return converted
}

func convertPermissionsEntityPart(parts []entity.PermissionsEntityPart) []dealer.PermissionsEntityPart {
	var converted []dealer.PermissionsEntityPart

	for _, part := range parts {
		var subPermissions []dealer.SubPermissions
		if part.SubPermissions != nil {
			subPermissions = convertSubPermissions(*part.SubPermissions)
		}
		converted = append(converted, dealer.PermissionsEntityPart{
			Title:          part.Title,
			Tag:            part.Tag,
			SubPermissions: &subPermissions,
		})
	}
	return converted
}

func convertSubPermissions(subs []entity.SubPermissions) []dealer.SubPermissions {
	var converted []dealer.SubPermissions
	for _, sub := range subs {
		converted = append(converted, dealer.SubPermissions{
			Title: sub.Title,
			Tag:   sub.Tag,
		})
	}
	return converted
}
