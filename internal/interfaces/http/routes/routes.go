package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/naren/b2b-backend/internal/interfaces/http/handlers"
	"github.com/naren/b2b-backend/internal/interfaces/http/middleware"
)

func SetupRoutes(
	router *gin.Engine,
	mw middleware.MiddlewareManager,
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	roleHandler *handlers.RoleHandler,
	pickupHandler *handlers.PickupHandler,
	tankHandler *handlers.TankHandler,
	auctionHandler *handlers.AuctionHandler,
	zoneHandler *handlers.ZoneHandler,
	collectorHandler *handlers.CollectorHandler,
	communityHandler *handlers.CommunityHandler,
	warehouseHandler *handlers.WarehouseHandler,
	donorHandler *handlers.DonorHandler,
	payoutHandler *handlers.PayoutHandler,
	pricingHandler *handlers.PricingHandler,
) {
	// Root and Health Check
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	v1 := router.Group("/api/v1")
	{
		// ----------------------------------------------------
		// Authentication Routes (anonymous / rate-limited)
		// ----------------------------------------------------
		auth := v1.Group("/auth")
		auth.Use(mw.RateLimiter(5, 10)) // stricter limits for auth
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.Refresh)
			auth.POST("/forgot-password", authHandler.ForgotPassword)
			auth.POST("/reset-password", authHandler.ResetPassword)
			auth.GET("/verify-email", authHandler.VerifyEmail) // GET request also supported for query link
			auth.POST("/verify-email", authHandler.VerifyEmail)
			auth.POST("/resend-verification", authHandler.ResendVerification)

			// Protected Auth endpoints
			protectedAuth := auth.Group("")
			protectedAuth.Use(mw.Auth())
			{
				protectedAuth.POST("/logout", mw.AuditLogger("USER_LOGOUT"), authHandler.Logout)
				protectedAuth.POST("/change-password", mw.AuditLogger("USER_CHANGE_PASSWORD"), authHandler.ChangePassword)
			}
		}

		// ----------------------------------------------------
		// Users Routes (Authenticated)
		// ----------------------------------------------------
		users := v1.Group("/users")
		users.Use(mw.Auth())
		{
			// READ_USER permission required for listing
			users.GET("", mw.RBAC("READ_USER"), userHandler.GetAllUsers)
			
			// Own-profile checks are performed inside the handlers for ID endpoints
			users.GET("/:id", userHandler.GetUserByID)
			users.PUT("/:id", mw.AuditLogger("USER_UPDATE"), userHandler.UpdateUser)

			// Admin-only operations
			users.POST("", mw.RBAC("CREATE_USER"), mw.AuditLogger("USER_CREATE"), userHandler.CreateUser)
			users.DELETE("/:id", mw.RBAC("DELETE_USER"), mw.AuditLogger("USER_DELETE"), userHandler.DeleteUser)
		}

		// ----------------------------------------------------
		// Roles Routes (Authenticated + Admin/SuperAdmin)
		// ----------------------------------------------------
		roles := v1.Group("/roles")
		roles.Use(mw.Auth(), mw.RBAC("MANAGE_ROLES"))
		{
			roles.GET("", roleHandler.GetAllRoles)
			roles.POST("", mw.AuditLogger("ROLE_CREATE"), roleHandler.CreateRole)
			roles.PUT("/:id", mw.AuditLogger("ROLE_UPDATE"), roleHandler.UpdateRole)
			roles.DELETE("/:id", mw.AuditLogger("ROLE_DELETE"), roleHandler.DeleteRole)
		}

		// ----------------------------------------------------
		// Permissions Routes (Authenticated + Admin/SuperAdmin)
		// ----------------------------------------------------
		permissions := v1.Group("/permissions")
		permissions.Use(mw.Auth(), mw.RBAC("MANAGE_PERMISSIONS"))
		{
			permissions.GET("", roleHandler.GetAllPermissions)
			permissions.POST("", mw.AuditLogger("PERMISSION_CREATE"), roleHandler.CreatePermission)
		}

		// ----------------------------------------------------
		// Audit Logs (Authenticated + SuperAdmin/Auditor)
		// ----------------------------------------------------
		auditLogs := v1.Group("/audit-logs")
		auditLogs.Use(mw.Auth(), mw.RBAC("VIEW_AUDIT_LOGS"))
		{
			auditLogs.GET("", roleHandler.GetAuditLogs)
		}

		// ----------------------------------------------------
		// Media Uploads (Authenticated)
		// ----------------------------------------------------
		v1.POST("/upload", mw.Auth(), handlers.UploadFile)

		// ----------------------------------------------------
		// Pickup Requests Routes (Authenticated)
		// ----------------------------------------------------
		pickups := v1.Group("/pickups")
		pickups.Use(mw.Auth())
		{
			pickups.POST("", mw.RBAC("CREATE_PICKUP_REQUEST"), mw.AuditLogger("PICKUP_CREATE"), pickupHandler.CreatePickupRequest)
			pickups.GET("", mw.RBAC("VIEW_PICKUP_STATUS"), pickupHandler.GetPickupRequests)
			pickups.GET("/:id", mw.RBAC("VIEW_PICKUP_STATUS"), pickupHandler.GetPickupByID)
			pickups.PUT("/:id/assign", mw.RBAC("ACCEPT_COLLECTION_TASK", "ASSIGN_TERRITORY"), mw.AuditLogger("PICKUP_ASSIGN"), pickupHandler.AssignPickupRequest)
			pickups.PUT("/:id/status", mw.RBAC("UPDATE_PICKUP_STATUS"), mw.AuditLogger("PICKUP_STATUS_UPDATE"), pickupHandler.UpdatePickupStatus)
			pickups.GET("/:id/tracking/stream", mw.RBAC("VIEW_PICKUP_STATUS"), pickupHandler.StreamTracking)
			pickups.GET("/:id/tracking/latest", mw.RBAC("VIEW_PICKUP_STATUS"), pickupHandler.GetLatestTracking)
		}

		// ----------------------------------------------------
		// Tank Inventory Routes (Authenticated + Warehouse Admin)
		// ----------------------------------------------------
		tanks := v1.Group("/tanks")
		tanks.Use(mw.Auth(), mw.RBAC("MANAGE_WAREHOUSE_INVENTORY"))
		{
			tanks.GET("", tankHandler.GetAllTanks)
			tanks.POST("", mw.AuditLogger("TANK_CREATE"), tankHandler.CreateTank)
			tanks.GET("/:id", tankHandler.GetTankByID)
			tanks.PUT("/:id/volume", mw.AuditLogger("TANK_VOLUME_UPDATE"), tankHandler.UpdateTankVolume)
			tanks.PUT("/:id/clean", mw.AuditLogger("TANK_CLEAN"), tankHandler.CleanTank)
		}

		// ----------------------------------------------------
		// Auction Lots Routes (Authenticated)
		// ----------------------------------------------------
		auctions := v1.Group("/auctions")
		auctions.Use(mw.Auth())
		{
			auctions.GET("", mw.RBAC("BROWSE_UCO_LOTS"), auctionHandler.GetAllLots)
			auctions.GET("/:id", mw.RBAC("BROWSE_UCO_LOTS"), auctionHandler.GetLotByID)
			auctions.POST("/:id/bids", mw.RBAC("PLACE_BIDS"), mw.AuditLogger("BID_PLACE"), auctionHandler.PlaceBid)

			// Admin/Warehouse lot management
			auctions.POST("", mw.RBAC("CREATE_INVENTORY_LOT"), mw.AuditLogger("AUCTION_LOT_CREATE"), auctionHandler.CreateAuctionLot)
			auctions.PUT("/:id/status", mw.RBAC("MANAGE_MARKETPLACE"), mw.AuditLogger("AUCTION_LOT_STATUS_UPDATE"), auctionHandler.UpdateAuctionStatus)
		}

		// ----------------------------------------------------
		// Zone Manager Routes (Authenticated + Zone Manager)
		// ----------------------------------------------------
		zone := v1.Group("/zone")
		zone.Use(mw.Auth(), mw.RBAC("MONITOR_ZONE_PERFORMANCE"))
		{
			zone.GET("/collectors", zoneHandler.GetCollectors)
			zone.GET("/donors", zoneHandler.GetDonors)
			zone.PUT("/collectors/:id/kyc", zoneHandler.ReviewCollectorKYC)
			zone.PUT("/collectors/:id/zone", zoneHandler.AssignCollectorZone)
			zone.POST("/collectors/:id/warn", zoneHandler.IssueCollectorWarning)
			zone.PUT("/collectors/:id/suspend", zoneHandler.SuspendCollector)

			zone.GET("/disputes", zoneHandler.GetDisputes)
			zone.GET("/disputes/:id", zoneHandler.GetDisputeByID)
			zone.PUT("/disputes/:id/resolve", zoneHandler.ResolveDispute)

			zone.GET("/analytics", zoneHandler.GetAnalytics)

			zone.GET("/config", zoneHandler.GetZoneConfig)
			zone.POST("/config", zoneHandler.CreateZoneConfig)
			zone.PUT("/config", zoneHandler.UpdateZoneConfig)
			zone.DELETE("/config/:id", zoneHandler.DeleteZoneConfig)

			zone.GET("/compliance", zoneHandler.GetComplianceCalendar)

			zone.GET("/requests", zoneHandler.GetRequests)
			zone.PUT("/requests/bulk-approve", zoneHandler.BulkApproveRequests)
			zone.PUT("/requests/:id/action", zoneHandler.HandleRequestAction)
		}

		// ----------------------------------------------------
		// Collector Routes (Authenticated + Collector)
		// ----------------------------------------------------
		collector := v1.Group("/collector")
		collector.Use(mw.Auth())
		{
			collector.POST("/shift", collectorHandler.CreateShift)
			collector.GET("/shift/active", collectorHandler.GetActiveShift)
			collector.PUT("/shift/end", collectorHandler.EndShift)
			collector.POST("/issues", collectorHandler.ReportIssue)
			collector.PUT("/location", collectorHandler.UpdateLocation)
			collector.GET("/tanks", collectorHandler.ListTanks)
			collector.POST("/deposit-oil", collectorHandler.DepositOil)
		}

		// ----------------------------------------------------
		// Community Routes (Authenticated)
		// ----------------------------------------------------
		community := v1.Group("/community")
		community.Use(mw.Auth())
		{
			community.GET("/summary", communityHandler.GetCommunitySummary)
			community.GET("/leaderboard", communityHandler.GetCommunityLeaderboard)
			community.GET("/stream", communityHandler.GetCommunityStream)
		}

		// ----------------------------------------------------
		// Warehouse Routes (Authenticated + Warehouse Admin)
		// ----------------------------------------------------
		warehouse := v1.Group("/warehouse")
		warehouse.Use(mw.Auth())
		{
			warehouse.POST("/weigh-in", warehouseHandler.WeighIn)
			warehouse.POST("/reject", warehouseHandler.RejectDelivery)
			warehouse.POST("/manifests", warehouseHandler.CreateManifest)
			warehouse.GET("/manifests", warehouseHandler.ListManifests)
			warehouse.POST("/reconciliation", warehouseHandler.SubmitReconciliation)
			warehouse.GET("/reconciliation", warehouseHandler.ListReconciliations)
			warehouse.POST("/emergency", warehouseHandler.LogEmergency)
			warehouse.POST("/transfers", warehouseHandler.SubmitTransfer)
			warehouse.GET("/transfers", warehouseHandler.ListTransfers)
			warehouse.GET("/staff", warehouseHandler.GetStaff)
			warehouse.GET("/reports", warehouseHandler.GetReports)
		}

		// ----------------------------------------------------
		// Donor Routes (Authenticated)
		// ----------------------------------------------------
		donor := v1.Group("/donor")
		donor.Use(mw.Auth())
		{
			donor.GET("/esg", donorHandler.GetESGReport)
		}
		// ----------------------------------------------------
		// Payouts Routes (Authenticated)
		// ----------------------------------------------------
		payouts := v1.Group("/payouts")
		payouts.Use(mw.Auth())
		{
			payouts.GET("", payoutHandler.ListPayouts)
			payouts.POST("", mw.RBAC("MANAGE_PAYOUTS", "CREATE_PAYOUT"), payoutHandler.CreatePayout)
		}

		// ----------------------------------------------------
		// Pricing Routes (Authenticated)
		// ----------------------------------------------------
		pricing := v1.Group("/pricing")
		pricing.Use(mw.Auth())
		{
			pricing.GET("", pricingHandler.GetPricingConfigs)
			pricing.PUT("", mw.RBAC("MANAGE_PRICING", "SUPER_ADMIN", "ADMIN"), pricingHandler.UpdatePricingConfigs)
		}
	}
}
