package handler

import (
	"encoding/csv"
	"strconv"
	"time"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/middleware"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/response"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/dto"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// FinanceHandler serves P9 finance, payouts, settings, dashboards, and admin management routes.
type FinanceHandler struct {
	financeUC application.FinanceUseCase
}

func NewFinanceHandler(financeUC application.FinanceUseCase) *FinanceHandler {
	return &FinanceHandler{financeUC: financeUC}
}

func parsePageLimit(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return page, limit
}

// --- Settings & Payout Schema ---

func (h *FinanceHandler) GetPayoutSchema(c *gin.Context) {
	settings, err := h.financeUC.GetSettings(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{
		"default_currency":      settings.DefaultCurrency,
		"platform_fee_bps":      settings.PlatformFeeBPS,
		"payout_fee_bps":        settings.PayoutFeeBPS,
		"payout_account_schema": settings.PayoutAccountSchema,
	})
}

func (h *FinanceHandler) GetSettings(c *gin.Context) {
	settings, err := h.financeUC.GetSettings(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToPlatformSettingsResponse(settings))
}

func (h *FinanceHandler) UpdateSettings(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	var req dto.UpdatePlatformSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}
	settings, err := h.financeUC.UpdateSettings(c.Request.Context(), claims.UserID, application.UpdatePlatformSettingsInput{
		DefaultCurrency:         req.DefaultCurrency,
		PlatformFeeBPS:          req.PlatformFeeBPS,
		PayoutFeeBPS:            req.PayoutFeeBPS,
		Timezone:                req.Timezone,
		SupportEmail:            req.SupportEmail,
		PayoutAccountSchema:     req.PayoutAccountSchema,
		RefundEnabledForOnline:  req.RefundEnabledForOnline,
		RefundEnabledForPOS:     req.RefundEnabledForPOS,
		RefundMinTakePercentBPS: req.RefundMinTakePercentBPS,
		POSCanScan:              req.POSCanScan,
		ExchangeRates:           req.ExchangeRates,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToPlatformSettingsResponse(settings))
}

// GetPublicSettings returns safe platform configuration for public clients.
func (h *FinanceHandler) GetPublicSettings(c *gin.Context) {
	settings, err := h.financeUC.GetSettings(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{
		"default_currency":      settings.DefaultCurrency,
		"platform_fee_bps":      settings.PlatformFeeBPS,
		"support_email":         settings.SupportEmail,
		"payout_account_schema": settings.PayoutAccountSchema,
		"pos_can_scan":          settings.POSCanScan,
		"exchange_rates":        settings.ExchangeRates,
		"categories": []gin.H{
			{"value": domain.CategoryConcert, "label": "Music & Concerts"},
			{"value": domain.CategoryConference, "label": "Tech & Conferences"},
			{"value": domain.CategoryWorkshop, "label": "Arts & Workshops"},
			{"value": domain.CategorySports, "label": "Sports"},
			{"value": domain.CategoryFestival, "label": "Festivals & Nightlife"},
			{"value": domain.CategoryOther, "label": "Other"},
		},
	})
}

// --- Organizer Payout Accounts ---

func (h *FinanceHandler) CreatePayoutAccount(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	var req dto.CreatePayoutAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}
	acc, err := h.financeUC.CreatePayoutAccount(c.Request.Context(), claims.UserID, application.CreatePayoutAccountInput{
		AccountType:   domain.PayoutAccountType(req.AccountType),
		Label:         req.Label,
		AccountName:   req.AccountName,
		AccountNumber: req.AccountNumber,
		Institution:   req.InstitutionCode,
		Details:       req.Details,
		IsDefault:     req.IsDefault,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Created(c, dto.ToPayoutAccountResponse(acc))
}

func (h *FinanceHandler) ListPayoutAccounts(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	accounts, err := h.financeUC.ListPayoutAccounts(c.Request.Context(), claims.UserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.PayoutAccountResponse, 0, len(accounts))
	for _, a := range accounts {
		resp = append(resp, dto.ToPayoutAccountResponse(a))
	}
	response.OK(c, resp)
}

func (h *FinanceHandler) DeactivatePayoutAccount(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	accountID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid payout account id", "must be a UUID")
		return
	}
	if err := h.financeUC.DeactivatePayoutAccount(c.Request.Context(), claims.UserID, accountID); err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, gin.H{"deactivated": true})
}

// --- Organizer Balance, Ledger, Payouts & Dashboard ---

func (h *FinanceHandler) GetOrganizerBalance(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	bal, err := h.financeUC.GetOrganizerBalance(c.Request.Context(), claims.UserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToOrganizerBalanceResponse(bal))
}

func (h *FinanceHandler) ListOrganizerBalances(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	balances, err := h.financeUC.ListOrganizerBalances(c.Request.Context(), claims.UserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.OrganizerBalanceResponse, 0, len(balances))
	for _, b := range balances {
		resp = append(resp, dto.ToOrganizerBalanceResponse(b))
	}
	response.OK(c, resp)
}

func (h *FinanceHandler) ListOrganizerLedger(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	page, limit := parsePageLimit(c)
	entries, total, err := h.financeUC.ListOrganizerLedger(c.Request.Context(), claims.UserID, page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.LedgerEntryResponse, 0, len(entries))
	for _, e := range entries {
		resp = append(resp, dto.ToLedgerEntryResponse(e))
	}
	response.OKWithMeta(c, resp, response.Meta{Total: total, Page: page, Limit: limit})
}

func (h *FinanceHandler) CreatePayoutRequest(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	var req dto.CreatePayoutRequestPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}
	accID, err := uuid.Parse(req.PayoutAccountID)
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid payout_account_id", "must be a UUID")
		return
	}
	created, err := h.financeUC.CreatePayoutRequest(c.Request.Context(), claims.UserID, application.CreatePayoutRequestInput{
		PayoutAccountID: accID,
		AmountMinor:     req.AmountMinor,
		Currency:        req.Currency,
		IdempotencyKey:  req.IdempotencyKey,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Created(c, dto.ToPayoutRequestResponse(created))
}

func (h *FinanceHandler) ListOrganizerPayoutRequests(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	page, limit := parsePageLimit(c)
	reqs, total, err := h.financeUC.ListOrganizerPayoutRequests(c.Request.Context(), claims.UserID, page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.PayoutRequestResponse, 0, len(reqs))
	for _, r := range reqs {
		resp = append(resp, dto.ToPayoutRequestResponse(r))
	}
	response.OKWithMeta(c, resp, response.Meta{Total: total, Page: page, Limit: limit})
}

func (h *FinanceHandler) CancelPayoutRequest(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	reqID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid payout request id", "must be a UUID")
		return
	}
	cancelled, err := h.financeUC.CancelPayoutRequest(c.Request.Context(), claims.UserID, reqID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToPayoutRequestResponse(cancelled))
}

func (h *FinanceHandler) GetOrganizerDashboard(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	dash, err := h.financeUC.GetOrganizerDashboard(c.Request.Context(), claims.UserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToOrganizerDashboardResponse(dash))
}

// --- Admin Finance, Payouts, Dashboards & Management ---

func (h *FinanceHandler) ListAllPayoutRequests(c *gin.Context) {
	page, limit := parsePageLimit(c)
	status := c.Query("status")
	reqs, total, err := h.financeUC.ListAllPayoutRequests(c.Request.Context(), status, page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.PayoutRequestResponse, 0, len(reqs))
	for _, r := range reqs {
		resp = append(resp, dto.ToPayoutRequestResponse(r))
	}
	response.OKWithMeta(c, resp, response.Meta{Total: total, Page: page, Limit: limit})
}

func (h *FinanceHandler) ApprovePayoutRequest(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	reqID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid payout request id", "must be a UUID")
		return
	}
	var req dto.ReviewPayoutRequest
	_ = c.ShouldBindJSON(&req)

	approved, err := h.financeUC.ApprovePayoutRequestWithOutcome(c.Request.Context(), claims.UserID, reqID, req.AdminNotes, req.SimulateOutcome, req.Async)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToPayoutRequestResponse(approved))
}

func (h *FinanceHandler) RejectPayoutRequest(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	reqID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid payout request id", "must be a UUID")
		return
	}
	var req dto.ReviewPayoutRequest
	_ = c.ShouldBindJSON(&req)

	rejected, err := h.financeUC.RejectPayoutRequest(c.Request.Context(), claims.UserID, reqID, req.AdminNotes)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToPayoutRequestResponse(rejected))
}

func (h *FinanceHandler) ListAllLedger(c *gin.Context) {
	page, limit := parsePageLimit(c)
	entries, total, err := h.financeUC.ListAllLedger(c.Request.Context(), page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.LedgerEntryResponse, 0, len(entries))
	for _, e := range entries {
		resp = append(resp, dto.ToLedgerEntryResponse(e))
	}
	response.OKWithMeta(c, resp, response.Meta{Total: total, Page: page, Limit: limit})
}

func (h *FinanceHandler) ReconcilePlatform(c *gin.Context) {
	report, err := h.financeUC.ReconcilePlatform(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToReconciliationResponse(report))
}

func (h *FinanceHandler) GetAdminDashboard(c *gin.Context) {
	dash, err := h.financeUC.GetAdminDashboard(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToAdminDashboardResponse(dash))
}

func (h *FinanceHandler) ListAdminSales(c *gin.Context) {
	page, limit := parsePageLimit(c)
	var eventID *uuid.UUID
	if raw := c.Query("event_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid event_id", "must be a UUID")
			return
		}
		eventID = &parsed
	}
	sales, total, err := h.financeUC.ListAdminSales(c.Request.Context(), domain.AdminSaleFilter{
		Channel: c.Query("channel"),
		Status:  c.Query("status"),
		EventID: eventID,
		Page:    page,
		Limit:   limit,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.BookingResponse, 0, len(sales))
	for _, b := range sales {
		resp = append(resp, dto.ToBookingResponse(b, nil, b.Tickets))
	}
	response.OKWithMeta(c, resp, response.Meta{Total: total, Page: page, Limit: limit})
}

// ExportSalesCSV streams a CSV report of platform sales (admin only).
func (h *FinanceHandler) ExportSalesCSV(c *gin.Context) {
	var eventID *uuid.UUID
	if raw := c.Query("event_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid event_id", "must be a UUID")
			return
		}
		eventID = &parsed
	}
	sales, _, err := h.financeUC.ListAdminSales(c.Request.Context(), domain.AdminSaleFilter{
		Channel: c.Query("channel"),
		Status:  c.Query("status"),
		EventID: eventID,
		Page:    1,
		Limit:   10000,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="sales-report.csv"`)
	w := csv.NewWriter(c.Writer)
	if err := w.Write([]string{
		"reference", "event_id", "channel", "status", "total_minor", "currency",
		"customer_name", "customer_phone", "pos_user_id", "created_at",
	}); err != nil {
		response.HandleError(c, err)
		return
	}
	for _, b := range sales {
		var posUserID string
		if b.POSUserID != nil {
			posUserID = b.POSUserID.String()
		}
		var customerName, customerPhone string
		if b.CustomerName != nil {
			customerName = *b.CustomerName
		}
		if b.CustomerPhone != nil {
			customerPhone = *b.CustomerPhone
		}
		if err := w.Write([]string{
			b.Reference,
			b.EventID.String(),
			string(b.Channel),
			string(b.Status),
			strconv.FormatInt(b.TotalMinor, 10),
			b.Currency,
			customerName,
			customerPhone,
			posUserID,
			b.CreatedAt.UTC().Format(time.RFC3339),
		}); err != nil {
			response.HandleError(c, err)
			return
		}
	}
	w.Flush()
}

func (h *FinanceHandler) ListAdminEvents(c *gin.Context) {
	page, limit := parsePageLimit(c)
	events, total, err := h.financeUC.ListAdminEvents(c.Request.Context(), c.Query("status"), page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.EventResponse, 0, len(events))
	for _, ev := range events {
		resp = append(resp, dto.ToEventResponse(ev))
	}
	response.OKWithMeta(c, resp, response.Meta{Total: total, Page: page, Limit: limit})
}

func (h *FinanceHandler) ListAdminUsers(c *gin.Context) {
	page, limit := parsePageLimit(c)
	users, total, err := h.financeUC.ListAdminUsers(c.Request.Context(), c.Query("role"), page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.AdminUserResponse, 0, len(users))
	for _, u := range users {
		resp = append(resp, dto.ToAdminUserResponse(u))
	}
	response.OKWithMeta(c, resp, response.Meta{Total: total, Page: page, Limit: limit})
}

func (h *FinanceHandler) UpdateAdminUser(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid user id", "must be a UUID")
		return
	}
	var req dto.UpdateAdminUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}
	var in application.UpdateAdminUserInput
	if req.Role != nil {
		r := domain.Role(*req.Role)
		in.Role = &r
	}
	if req.Status != nil {
		s := domain.UserStatus(*req.Status)
		in.Status = &s
	}
	updated, err := h.financeUC.UpdateAdminUser(c.Request.Context(), claims.UserID, targetID, in)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToAdminUserResponse(updated))
}

// --- POS Sales History & Event Attendance ---

func (h *FinanceHandler) ListPOSSales(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	page, limit := parsePageLimit(c)
	var eventID *uuid.UUID
	if raw := c.Query("event_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid event_id", "must be a UUID")
			return
		}
		eventID = &parsed
	}
	sales, total, err := h.financeUC.ListPOSSales(c.Request.Context(), claims.UserID, claims.Role, eventID, page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.BookingResponse, 0, len(sales))
	for _, b := range sales {
		resp = append(resp, dto.ToBookingResponse(b, nil, b.Tickets))
	}
	response.OKWithMeta(c, resp, response.Meta{Total: total, Page: page, Limit: limit})
}

func (h *FinanceHandler) ListEventAttendance(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "must be a UUID")
		return
	}
	page, limit := parsePageLimit(c)
	records, total, err := h.financeUC.ListEventAttendance(c.Request.Context(), claims.UserID, claims.Role, eventID, page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.AttendanceRecordResponse, 0, len(records))
	for _, r := range records {
		resp = append(resp, dto.ToAttendanceRecordResponse(r))
	}
	response.OKWithMeta(c, resp, response.Meta{Total: total, Page: page, Limit: limit})
}

func (h *FinanceHandler) ListEventCheckInConflicts(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "must be a UUID")
		return
	}
	page, limit := parsePageLimit(c)
	records, total, err := h.financeUC.ListEventCheckInConflicts(c.Request.Context(), claims.UserID, claims.Role, eventID, page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.CheckInConflictResponse, 0, len(records))
	for _, r := range records {
		resp = append(resp, dto.ToCheckInConflictResponse(r))
	}
	response.OKWithMeta(c, resp, response.Meta{Total: total, Page: page, Limit: limit})
}

// ListOrganizerRefundRequests lists refund requests for the organizer's events.
func (h *FinanceHandler) ListOrganizerRefundRequests(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only organizers can list refund requests")
		return
	}
	profile, err := h.financeUC.GetOrganizerProfileByUserID(c.Request.Context(), claims.UserID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	page, limit := parsePageLimit(c)
	requests, total, err := h.financeUC.ListRefundRequestsByOrganizer(c.Request.Context(), profile.ID, page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	resp := make([]dto.RefundRequestResponse, 0, len(requests))
	for _, r := range requests {
		resp = append(resp, dto.ToRefundRequestResponse(r))
	}
	response.OKWithMeta(c, resp, response.Meta{Total: total, Page: page, Limit: limit})
}

// ApproveRefundRequest approves a refund request.
func (h *FinanceHandler) ApproveRefundRequest(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only organizers can approve refund requests")
		return
	}
	requestID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid refund request id", "must be a UUID")
		return
	}
	var req dto.RefundReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}
	approved, err := h.financeUC.ApproveRefundRequest(c.Request.Context(), claims.UserID, requestID, req.AdminNotes)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToRefundRequestResponse(approved))
}

// RejectRefundRequest rejects a refund request.
func (h *FinanceHandler) RejectRefundRequest(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	if claims.Role != domain.RoleOrganizer {
		response.Forbidden(c, "only organizers can reject refund requests")
		return
	}
	requestID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid refund request id", "must be a UUID")
		return
	}
	var req dto.RefundReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid request payload", err.Error())
		return
	}
	rejected, err := h.financeUC.RejectRefundRequest(c.Request.Context(), claims.UserID, requestID, req.AdminNotes)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToRefundRequestResponse(rejected))
}

// ListOrganizerEventSales returns online and POS bookings for an organizer-owned event.
func (h *FinanceHandler) ListOrganizerEventSales(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid event id", "id must be a UUID")
		return
	}
	page, limit := parsePageLimit(c)
	channel := c.Query("channel")
	items, total, err := h.financeUC.ListOrganizerEventSales(c.Request.Context(), claims.UserID, eventID, channel, page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	out := make([]dto.BookingResponse, 0, len(items))
	for _, b := range items {
		out = append(out, dto.ToBookingResponse(b, nil, nil))
	}
	response.OKWithMeta(c, out, response.Meta{Total: total, Page: page, Limit: limit})
}

// ListOrganizerSales returns online and POS bookings across all events owned by the organizer.
func (h *FinanceHandler) ListOrganizerSales(c *gin.Context) {
	claims, ok := middleware.UserFromCtx(c)
	if !ok {
		response.Unauthorized(c, "missing authorization token")
		return
	}
	page, limit := parsePageLimit(c)
	var eventID *uuid.UUID
	if raw := c.Query("event_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.BadRequest(c, "VALIDATION_FAILED", "invalid event_id", "must be a UUID")
			return
		}
		eventID = &parsed
	}
	items, total, err := h.financeUC.ListOrganizerSales(c.Request.Context(), claims.UserID, domain.AdminSaleFilter{
		Channel: c.Query("channel"),
		Status:  c.Query("status"),
		EventID: eventID,
		Page:    page,
		Limit:   limit,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}
	out := make([]dto.BookingResponse, 0, len(items))
	for _, b := range items {
		out = append(out, dto.ToBookingResponse(b, nil, nil))
	}
	response.OKWithMeta(c, out, response.Meta{Total: total, Page: page, Limit: limit})
}

// AdminGetOrganizerDashboard returns financial and sales KPIs for a specific organizer profile.
func (h *FinanceHandler) AdminGetOrganizerDashboard(c *gin.Context) {
	profileID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid organizer id", "id must be a UUID")
		return
	}
	dash, err := h.financeUC.GetOrganizerDashboardByProfileID(c.Request.Context(), profileID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.OK(c, dto.ToOrganizerDashboardResponse(dash))
}

// AdminListOrganizerPayouts returns payout request history for a specific organizer profile.
func (h *FinanceHandler) AdminListOrganizerPayouts(c *gin.Context) {
	profileID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "VALIDATION_FAILED", "invalid organizer id", "id must be a UUID")
		return
	}
	page, limit := parsePageLimit(c)
	items, total, err := h.financeUC.ListOrganizerPayoutsByProfileID(c.Request.Context(), profileID, page, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	out := make([]dto.PayoutRequestResponse, 0, len(items))
	for _, p := range items {
		out = append(out, dto.ToPayoutRequestResponse(p))
	}
	response.OKWithMeta(c, out, response.Meta{Total: total, Page: page, Limit: limit})
}
