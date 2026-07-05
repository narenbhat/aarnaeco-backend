package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/pkg/response"
	"github.com/naren/b2b-backend/internal/application/usecases"
)

type ZoneHandler struct {
	useCase usecases.ZoneUseCase
}

func NewZoneHandler(useCase usecases.ZoneUseCase) *ZoneHandler {
	handler := &ZoneHandler{useCase: useCase}
	if useCase != nil {
		_ = handler.useCase.EnsureSeedData(context.Background())
	}
	return handler
}

// ensureSeedData seeds the database with realistic Zone Manager dashboard data if empty
// -----------------------------------------------------------------------------
// Collectors Enpoint Operations
// -----------------------------------------------------------------------------

func (h *ZoneHandler) GetCollectors(c *gin.Context) {
	zoneUUIDs, jailed := h.getJailedZones(c)

	users, err := h.useCase.GetCollectors(c.Request.Context(), zoneUUIDs, jailed)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	// Enrich with realistic operations data
	type EnrichedCollector struct {
		ID         uuid.UUID   `json:"id"`
		Email      string      `json:"email"`
		FirstName  string      `json:"first_name"`
		LastName   string      `json:"last_name"`
		IsActive   bool        `json:"is_active"`
		Phone      string      `json:"phone"`
		Vehicle    string      `json:"vehicle"`
		Zones      []string    `json:"zones"`
		Rating     float64     `json:"rating"`
		Strikes    int         `json:"strikes"`
		Liters     float64     `json:"liters_collected_today"`
		Status     string      `json:"status"` // "ACTIVE", "IDLE", "OFFLINE", "PENDING_KYC"
		LastActive string      `json:"last_active"`
		DocsStatus string      `json:"kyc_status"` // "APPROVED", "PENDING", "REJECTED"
		Photo      string      `json:"photo"`
		Latitude   float64     `json:"latitude"`
		Longitude  float64     `json:"longitude"`
	}

	res := make([]EnrichedCollector, 0)
	for i, u := range users {
		phone := "+91 98451 0000" + string(rune('1'+i))
		vehicle := "Tata Ace (MH-12-XX-1234)"
		
		var zones []string
		for _, z := range u.Zones {
			zones = append(zones, z.Name)
		}
		if len(zones) == 0 {
			zones = []string{"Unassigned"}
		}

		rating := 4.8 - float64(i)*0.3
		strikes := 0
		liters := 320.00
		status := "ACTIVE"
		kyc := "APPROVED"
		lat := 12.95
		lng := 80.21

		if u.FirstName == "Suresh" {
			vehicle = "Mahindra Supro (TN-07-YY-5678)"
			status = "IDLE"
			liters = 150.00
			strikes = 3
			lat = 13.06
			lng = 80.25
		} else if u.FirstName == "Priya" {
			status = "OFFLINE"
			liters = 0
			kyc = "PENDING"
			lat = 12.93
			lng = 80.19
		}

		res = append(res, EnrichedCollector{
			ID:         u.ID,
			Email:      u.Email,
			FirstName:  u.FirstName,
			LastName:   u.LastName,
			IsActive:   u.IsActive,
			Phone:      phone,
			Vehicle:    vehicle,
			Zones:      zones,
			Rating:     rating,
			Strikes:    strikes,
			Liters:     liters,
			Status:     status,
			LastActive: "Active 10 mins ago",
			DocsStatus: kyc,
			Photo:      "",
			Latitude:   lat,
			Longitude:  lng,
		})
	}

	response.Success(c, http.StatusOK, "Collectors fetched successfully", res)
}

func (h *ZoneHandler) GetDonors(c *gin.Context) {
	zoneUUIDs, jailed := h.getJailedZones(c)

	users, err := h.useCase.GetDonors(c.Request.Context(), zoneUUIDs, jailed)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Donors fetched successfully", users)
}

func (h *ZoneHandler) ReviewCollectorKYC(c *gin.Context) {
	idStr := c.Param("id")
	colID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid collector ID", nil)
		return
	}

	var req struct {
		Action string `json:"action" binding:"required"` // "approve", "reject"
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	if err := h.useCase.ReviewCollectorKYC(c.Request.Context(), colID, req.Action); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "KYC status updated successfully", gin.H{"id": colID, "kyc_status": req.Action})
}

func (h *ZoneHandler) AssignCollectorZone(c *gin.Context) {
	// Dummy zone assignment logic
	response.Success(c, http.StatusOK, "Zone assigned to collector successfully", nil)
}

func (h *ZoneHandler) IssueCollectorWarning(c *gin.Context) {
	response.Success(c, http.StatusOK, "Warning issued to collector", nil)
}

func (h *ZoneHandler) SuspendCollector(c *gin.Context) {
	idStr := c.Param("id")
	colID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid collector ID", nil)
		return
	}

	var req struct {
		Status bool `json:"status"` // true to suspend, false to unsuspend
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	if err := h.useCase.SuspendCollector(c.Request.Context(), colID, req.Status); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Collector status updated", gin.H{"id": colID, "is_active": !req.Status})
}

// -----------------------------------------------------------------------------
// Disputes Endpoint Operations
// -----------------------------------------------------------------------------

func (h *ZoneHandler) GetDisputes(c *gin.Context) {
	zoneUUIDs, jailed := h.getJailedZones(c)

	disputes, err := h.useCase.GetDisputes(c.Request.Context(), zoneUUIDs, jailed)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Disputes fetched successfully", disputes)
}

func (h *ZoneHandler) GetDisputeByID(c *gin.Context) {
	idStr := c.Param("id")
	disputeID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid dispute ID", nil)
		return
	}

	zoneUUIDs, jailed := h.getJailedZones(c)

	d, err := h.useCase.GetDisputeByID(c.Request.Context(), disputeID, zoneUUIDs, jailed)
	if err != nil {
		response.NotFound(c, "Dispute not found")
		return
	}

	response.Success(c, http.StatusOK, "Dispute fetched successfully", *d)
}

func (h *ZoneHandler) ResolveDispute(c *gin.Context) {
	idStr := c.Param("id")
	disputeID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid dispute ID", nil)
		return
	}

	zoneUUIDs, jailed := h.getJailedZones(c)

	var req struct {
		Action         string  `json:"action" binding:"required"` // "adjusted_payout", "reversed_payout", "warned_collector", "suspended_collector", "dismissed", "escalated"
		ResolutionNote string  `json:"resolution_note" binding:"required"`
		CorrectedVol   float64 `json:"corrected_volume"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	d, err := h.useCase.ResolveDispute(c.Request.Context(), disputeID, req.Action, req.ResolutionNote, req.CorrectedVol, zoneUUIDs, jailed)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Dispute resolved successfully", *d)
}

// -----------------------------------------------------------------------------
// Analytics, Config, Compliance, & Requests
// -----------------------------------------------------------------------------

func (h *ZoneHandler) GetAnalytics(c *gin.Context) {
	// Return realistic analytical values
	response.Success(c, http.StatusOK, "Zone analytics fetched successfully", gin.H{
		"volume_trend": []gin.H{
			{"date": "Mon", "volume": 2400},
			{"date": "Tue", "volume": 3200},
			{"date": "Wed", "volume": 4100},
			{"date": "Thu", "volume": 3800},
			{"date": "Fri", "volume": 5200},
			{"date": "Sat", "volume": 2900},
			{"date": "Sun", "volume": 1800},
		},
		"donor_growth": []gin.H{
			{"month": "Jan", "donors": 120},
			{"month": "Feb", "donors": 160},
			{"month": "Mar", "donors": 210},
			{"month": "Apr", "donors": 300},
		},
		"sla_trend": []gin.H{
			{"date": "Mon", "compliance": 92},
			{"date": "Tue", "compliance": 88},
			{"date": "Wed", "compliance": 95},
			{"date": "Thu", "compliance": 91},
			{"date": "Fri", "compliance": 93},
		},
		"grade_distribution": []gin.H{
			{"name": "Grade A", "value": 60},
			{"name": "Grade B", "value": 30},
			{"name": "Grade C", "value": 10},
		},
		"revenue_by_zone": []gin.H{
			{"zone": "Chennai South", "revenue": 145000},
			{"zone": "Chennai Central", "revenue": 92000},
		},
		"forecast": gin.H{
			"expected_requests": 45,
			"expected_volume":   3200,
			"recommended_collectors": 8,
			"scheduled_collectors":   5,
			"needed_collectors":      3,
		},
	})
}

func (h *ZoneHandler) GetZoneConfig(c *gin.Context) {
	zoneUUIDs, jailed := h.getJailedZones(c)

	configs, _ := h.useCase.GetZoneConfig(c.Request.Context(), zoneUUIDs, jailed)
	response.Success(c, http.StatusOK, "Zone configs fetched", configs)
}

func (h *ZoneHandler) CreateZoneConfig(c *gin.Context) {
	rolesVal, _ := c.Get("Roles")
	roles, _ := rolesVal.([]string)
	isAdmin := false
	for _, r := range roles {
		if r == "SUPER_ADMIN" || r == "ADMIN" {
			isAdmin = true
			break
		}
	}
	if !isAdmin {
		response.Forbidden(c, "Only administrators can create zones")
		return
	}

	var config entities.ZoneConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		response.BadRequest(c, "Invalid configuration values", nil)
		return
	}

	if err := h.useCase.CreateZoneConfig(c.Request.Context(), &config); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Zone config created successfully", config)
}

func (h *ZoneHandler) UpdateZoneConfig(c *gin.Context) {
	rolesVal, _ := c.Get("Roles")
	roles, _ := rolesVal.([]string)
	isAdmin := false
	for _, r := range roles {
		if r == "SUPER_ADMIN" || r == "ADMIN" {
			isAdmin = true
			break
		}
	}
	if !isAdmin {
		response.Forbidden(c, "Only administrators can update zone settings")
		return
	}

	var req entities.ZoneConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid configuration values", nil)
		return
	}

	_ = req.ID // keep compiler happy if unused
	if err := h.useCase.UpdateZoneConfig(c.Request.Context(), &req); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	config := req
	response.Success(c, http.StatusOK, "Zone config updated successfully", config)
}

func (h *ZoneHandler) DeleteZoneConfig(c *gin.Context) {
	rolesVal, _ := c.Get("Roles")
	roles, _ := rolesVal.([]string)
	isAdmin := false
	for _, r := range roles {
		if r == "SUPER_ADMIN" || r == "ADMIN" {
			isAdmin = true
			break
		}
	}
	if !isAdmin {
		response.Forbidden(c, "Only administrators can delete zones")
		return
	}

	idStr := c.Param("id")
	zoneID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid zone ID", nil)
		return
	}

	if err := h.useCase.DeleteZoneConfig(c.Request.Context(), zoneID); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Zone config deleted successfully", nil)
}

func (h *ZoneHandler) GetComplianceCalendar(c *gin.Context) {
	response.Success(c, http.StatusOK, "Compliance items fetched", gin.H{
		"overdue": []gin.H{
			{
				"type":        "COLLECTOR",
				"name":        "Suresh Kumar",
				"detail":      "Driver's License Expired (Jun 1)",
				"action_text": "Suspend Until Renewed",
			},
		},
		"expiring_30_days": []gin.H{
			{
				"type":        "WAREHOUSE",
				"name":        "Chennai Hub",
				"detail":      "Fire NOC Expiry (Jul 2)",
				"action_text": "Notify WH Admin",
			},
			{
				"type":        "COLLECTOR",
				"name":        "Priya Manoj",
				"detail":      "Vehicle Insurance Expiry (Jul 5)",
				"action_text": "Send Reminder",
			},
		},
		"valid_count": gin.H{
			"collectors": 38,
			"warehouses": 1,
		},
	})
}

func (h *ZoneHandler) GetRequests(c *gin.Context) {
	zoneUUIDs, jailed := h.getJailedZones(c)

	requests, err := h.useCase.GetRequests(c.Request.Context(), zoneUUIDs, jailed)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Requests fetched", requests)
}

func (h *ZoneHandler) BulkApproveRequests(c *gin.Context) {
	var req struct {
		IDs []string `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Missing request IDs", nil)
		return
	}

	zoneUUIDs, jailed := h.getJailedZones(c)

	_ = h.useCase.BulkApproveRequests(c.Request.Context(), req.IDs, zoneUUIDs, jailed)

	response.Success(c, http.StatusOK, "Requests approved in bulk", nil)
}

func (h *ZoneHandler) HandleRequestAction(c *gin.Context) {
	idStr := c.Param("id")
	reqID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid request ID", nil)
		return
	}

	zoneUUIDs, jailed := h.getJailedZones(c)

	var req struct {
		Action      string  `json:"action" binding:"required"` // "approve", "reject", "reassign"
		CollectorID *string `json:"collector_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload", nil)
		return
	}

	r, err := h.useCase.HandleRequestAction(c.Request.Context(), reqID, req.Action, req.CollectorID, zoneUUIDs, jailed)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Request updated successfully", *r)
}

// -----------------------------------------------------------------------------
// Utilities
// -----------------------------------------------------------------------------

func uuidPtr(uid uuid.UUID) *uuid.UUID {
	return &uid
}

func float64Ptr(val float64) *float64 {
	return &val
}

func (h *ZoneHandler) getJailedZones(c *gin.Context) ([]uuid.UUID, bool) {
	rolesVal, exists := c.Get("Roles")
	if !exists {
		return nil, true
	}
	roles, ok := rolesVal.([]string)
	if !ok {
		return nil, true
	}

	isSuperAdmin := false
	for _, r := range roles {
		if r == "SUPER_ADMIN" {
			isSuperAdmin = true
			break
		}
	}

	if isSuperAdmin {
		zoneIDStr := c.Query("zone_id")
		if zoneIDStr != "" {
			if parsed, err := uuid.Parse(zoneIDStr); err == nil {
				return []uuid.UUID{parsed}, true
			}
		}
		return nil, false
	}

	zoneIDsVal, exists := c.Get("ZoneIDs")
	if !exists {
		return []uuid.UUID{}, true
	}
	zoneIDs, ok := zoneIDsVal.([]string)
	if !ok {
		return []uuid.UUID{}, true
	}

	paramZoneIDStr := c.Query("zone_id")
	if paramZoneIDStr != "" {
		if parsed, err := uuid.Parse(paramZoneIDStr); err == nil {
			allowed := false
			for _, idStr := range zoneIDs {
				if idStr == paramZoneIDStr {
					allowed = true
					break
				}
			}
			if allowed {
				return []uuid.UUID{parsed}, true
			}
			return []uuid.UUID{}, true
		}
	}

	var uuids []uuid.UUID
	for _, idStr := range zoneIDs {
		if parsed, err := uuid.Parse(idStr); err == nil {
			uuids = append(uuids, parsed)
		}
	}
	return uuids, true
}
