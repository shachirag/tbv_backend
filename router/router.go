package router

import (
	"os"
	"tbvAssistant/handlers"
	"tbvAssistant/handlers/admin/dealer"
	"tbvAssistant/handlers/admin/district"
	incidentsHandlers "tbvAssistant/handlers/admin/incidents"
	"tbvAssistant/handlers/admin/masterAgent"
	"tbvAssistant/handlers/admin/salesEntry"
	storeHandlers "tbvAssistant/handlers/admin/store"
	textHandler "tbvAssistant/handlers/admin/textHandler"
	websiteUsersHandlers "tbvAssistant/handlers/admin/websiteusers"
	"tbvAssistant/handlers/commonApis"
	auth "tbvAssistant/handlers/customer/auth"
	incidentHandlers "tbvAssistant/handlers/customer/incident"
	"tbvAssistant/handlers/customer/sales"
	"tbvAssistant/handlers/scripts"
	"tbvAssistant/handlers/scripts/newScripts"
	"tbvAssistant/middlewares"

	"github.com/gofiber/fiber/v2"
)

func CustomerSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")
	// app.Get("/get-data", incidentsHandlers.UpdateStoreIds)
	app.Get("/get-data", newScripts.AddIsDeletedInIncident)

	app.Get("/get-all-stores", auth.FetchAllStores)
	app.Post("/import-stores", scripts.NewImportStore)
	// app.Get("/add-id", scripts.UpdateStoreWithUserIds)
	app.Get("/din", newScripts.AddDinInDealer)
	// app.Post("/update-sale-to-int", scripts.UpdateSimToInt64)

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)
	app.Post("/fix-grammer", textHandler.GenerateTextHandler)
	app.Post("/validate-link", dealer.ValidateEmailLink)
	app.Get("/get-usa-states", auth.FetchUsaStates)

	/* ---------- Protected Routes ----- */
	secret := os.Getenv("JWT_SECRET_KEY")
	jwt := middlewares.NewAuthMiddleware(secret)

	customer := app.Group("/customer")
	customer.Post("/signup", auth.SignupCustomer)
	customer.Post("/verify-otp-for-signup", auth.VerifyOtpForSignup)
	customer.Post("/verify-otp-for-signup-outer", auth.VerifyOtpForSignupMasterAgentRep)
	customer.Get("/get-brands-types", incidentHandlers.FetchbrandsAndTypes)

	customerAdmin := app.Group("/customerAdmin")
	customerAdmin.Post("/login", auth.LoginCustomer)
	customerAdmin.Post("/forgot-password", auth.ForgotPassword)
	customerAdmin.Post("/verify-otp", auth.VerifyOtp)
	customerAdmin.Put("/reset-password", auth.ResetPasswordAfterOtp)
	customerAdmin.Post("/resend-otp", auth.ResendOTP)

	customerAdminCommon := customerAdmin.Group("/common")
	customerAdminCommon.Use(jwt, middlewares.Data)
	customerAdminCommon.Get("/get-all-inboxes", commonApis.FetchAllInboxesWithPagination)
	customerAdminCommon.Get("/get-inbox-detail", commonApis.FetchInboxById)
	customerAdminCommon.Get("/get-inbox-keys", commonApis.GetAllInboxWithCustomResponse)
	customerAdminCommon.Post("/acceptOrRejectRequest", commonApis.AcceptOrRejectRequest)
	customerAdminCommon.Post("/send-email-link", commonApis.SendEmailLink)
	customerAdminCommon.Delete("/delete-user", commonApis.DeleteUser)
	customerAdminCommon.Put("/edit-user", commonApis.EditUser)
	customerAdminCommon.Get("/get-permissions", commonApis.FetchPermissions)
	customerAdminCommon.Get("/get-unused-stores", commonApis.FetchStoresBasedOnRole)
	customerAdminCommon.Get("/get-all-customers", commonApis.FetchAllCustomersWithPagination)
	customerAdminCommon.Get("/get-customer-detail", commonApis.FetchCustomerById)
	customerAdminCommon.Put("/edit-customer", commonApis.EditCustomer)
	customerAdminCommon.Get("/get-store-detail", commonApis.FetchStoreById)
	customerAdminCommon.Post("/send-email-link-md", dealer.SendEmailLinkDealerAndMasterAgent)
	customerAdminCommon.Get("/listing-detail", commonApis.ListingDetail)
	customerAdminCommon.Get("/get-store-listings", commonApis.FetchStoreTabListing)

	customerAdminProfile := customerAdmin.Group("/profile")
	customerAdminProfile.Use(jwt, middlewares.Data)
	customerAdminProfile.Get("/get-customer-data", jwt, auth.FetchCustomerById)
	customerAdminProfile.Put("/change-password", jwt, auth.ChangeCustomerPassword)
	customerAdminProfile.Put("/update-customer", jwt, auth.UpdateCustomer)
	customerAdminProfile.Post("/auto-approval-request", jwt, auth.ChangeIsApprovalRequest)

	incident := customer.Group("/incidents")
	incident.Use(jwt, middlewares.Data)
	incident.Post("/add-incident", incidentHandlers.AddIncident)
	incident.Get("/get-incidents", incidentHandlers.FetchIncidentsWithPagination)
	incident.Delete("/delete-incident", incidentHandlers.DeleteIncident)

	customerSales := customer.Group("/sales")
	customerSales.Use(jwt, middlewares.Data)
	customerSales.Get("/get-ports", sales.FetchPorts)
	customerSales.Get("/get-sales-by-salesId", sales.FetchSalesBySaleId)
	customerSales.Get("/get-carriers", sales.FetchCareers)
	customerSales.Get("/get-store-customers", sales.FetchCustomersByStore)
	customerSales.Get("/get-modelSkus", sales.FetchModelSkus)
	customerSales.Get("/get-plans", sales.FetchPlans)
	customerSales.Post("/add-sales", sales.AddSales)
	customerSales.Get("/listing", sales.FetcSalesWithPagination)
	customerSales.Get("/get-all-sales", sales.GetAllSalesWithCustomResponse)
	customerSales.Put("/update-sale", sales.EditSalesChirag)
	customerSales.Delete("/delete-sale", sales.DeleteSale)
	customerSales.Post("/import-sales", sales.ImportSales)
	customerSales.Get("/export-sales", sales.ExportSaleByStore)

	admin := app.Group("/admin")
	admin.Get("/get-sheets-data", websiteUsersHandlers.FetchSheetsData)

	adminSalesEntry := admin.Group("/salesEntry")
	adminSalesEntry.Use(jwt, middlewares.Data)
	adminSalesEntry.Post("/add", salesEntry.AddSalesEntry)
	adminSalesEntry.Put("/edit", salesEntry.UpdateSalesEntry)
	adminSalesEntry.Get("/listing", salesEntry.FetcSalesEntriesWithPagination)
	adminSalesEntry.Post("/swap-serialNumber", salesEntry.SwapSerialNumber)
	adminSalesEntry.Get("/detail", salesEntry.FetchSalesEntryById)
	adminSalesEntry.Delete("/delete", salesEntry.DeleteSalesEntry)
	adminSalesEntry.Get("/get-portTypes", salesEntry.FetchPortTypes)
	adminSalesEntry.Get("/get-kitt", salesEntry.FetchKittTypes)
	adminSalesEntry.Get("/get-planTypes", salesEntry.FetchPlanTypes)
	adminSalesEntry.Get("/get-modelSkuTypes", salesEntry.FetchModelSkuTypes)
	adminSalesEntry.Post("/add-portTypes", salesEntry.AddPortTypes)
	adminSalesEntry.Post("/add-kitt", salesEntry.AddKitt)
	adminSalesEntry.Post("/add-planTypes", salesEntry.AddPlanTypes)
	adminSalesEntry.Post("/add-modelSkuTypes", salesEntry.AddModelSku)
	adminSalesEntry.Post("/add-plans-from-excel", salesEntry.AddPlanFromExcelData)
	adminSalesEntry.Post("/add-modelSkus-from-excel", salesEntry.AddModelSkuFromExcelData)
	adminSalesEntry.Get("/get-sales-entry-data", salesEntry.GetAllSalesWithCustomResponse)

	adminIncident := admin.Group("/incidents")
	adminIncident.Use(jwt, middlewares.Data)
	adminIncident.Get("/get-incidents", incidentsHandlers.FetchAdminIncidentsWithPagination)
	adminIncident.Get("/get-incident-detail", incidentsHandlers.FetchIncidentById)
	adminIncident.Put("/update-incident", incidentsHandlers.UpdateIncident)
	adminIncident.Get("/export-incidents", incidentsHandlers.ExportIncidents)

	websiteUsers := admin.Group("/websiteUsers")
	websiteUsers.Use(jwt, middlewares.Data)
	websiteUsers.Get("/get-website-users", websiteUsersHandlers.FetchWebsiteUsersWithPagination)
	websiteUsers.Delete("/delete-user", websiteUsersHandlers.DeleteUser)
	websiteUsers.Post("/add-permissions", websiteUsersHandlers.AddPermission)
	websiteUsers.Post("/add-user", websiteUsersHandlers.AddUser)
	websiteUsers.Post("/add-store", websiteUsersHandlers.AddStore)

	stores := admin.Group("/stores")
	stores.Use(jwt, middlewares.Data)
	stores.Get("/get-all-stores", storeHandlers.FetchStoresWithPagination)
	stores.Get("/get-store-keys", storeHandlers.GetAllStoresWithCustomResponse)
	stores.Get("/get-store-districts", district.FetchStoreDistricts)
	stores.Post("/get-email-already-exist", storeHandlers.GetAlreadyEmailExistsOrNot)
	stores.Post("/add-store", storeHandlers.AddStore)
	stores.Delete("/delete-store", storeHandlers.DeleteStore)
	stores.Put("/edit-store", storeHandlers.EditStore)
	stores.Get("/get-unused-dealers-masterAgents", storeHandlers.FetchUnusedMasterAgentsAndDealers)

	dealers := admin.Group("/dealers")
	dealers.Use(jwt, middlewares.Data)
	dealers.Get("/get-all-dealers", dealer.FetchDealersWithPagination)
	dealers.Get("/get-dealer-keys", dealer.GetAllDealerWithCustomResponse)
	dealers.Get("/get-dealer-detail", dealer.FetchDealerById)
	dealers.Get("/get-all-listings", dealer.FetchDealerTabListing)
	dealers.Get("/get-unused-district-and-stores", dealer.FetchDealersDistrictsAndStores)
	dealers.Get("/get-districts-stores-by-districtManager", dealer.FetchDistrictsStoresByDistrictManager)

	masterAgents := admin.Group("/masterAgents")
	masterAgents.Use(jwt, middlewares.Data)
	masterAgents.Get("/get-all-masterAgents", masterAgent.FetchMasterAgentsWithPagination)
	masterAgents.Post("/add-masterAgent-representative", masterAgent.AddMasterAgentRepresentative)
	masterAgents.Post("/delete-masterAgent-representative", masterAgent.DeleteMasterAgentRepresentative)
	masterAgents.Post("/send-login-creds", masterAgent.SendLoginCredsToMasterAgent)
	masterAgents.Get("/get-masterAgent-detail", masterAgent.FetchMasterAgentById)
	masterAgents.Get("/get-masterAgent-keys", masterAgent.GetAllMasterAgentWithCustomResponse)

	districts := customerAdmin.Group("/districts")
	districts.Use(jwt, middlewares.Data)
	districts.Get("/get-all-districts", district.FetchDistricts)
	districts.Post("/add-district", district.AddDistrict)
	districts.Delete("/delete-district", district.DeleteDistrict)
	districts.Get("/get-district-detail", district.FetchDistrictById)
	districts.Put("/edit-district", district.EditDistrict)
	districts.Get("/get-unused-stores", district.FetchStoresInDitrictTab)
	districts.Get("/get-unused-district-managers", district.FetchDistrictManagersInDistrictTab)

	// userRole := customerAdmin.Group("/userRole")
	// userRole.Use(jwt, middlewares.Data)
	// userRole.Get("/fetchDistrictStores", userRoleHandlers.FetchDistrictStores)

}
