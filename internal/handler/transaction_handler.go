package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"finvera-be/internal/dto"
	"finvera-be/internal/repository"
	"finvera-be/internal/service"
	"finvera-be/pkg/apperrors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// allowedTransactionTypes is the whitelist for the type query filter.
var allowedTransactionTypes = map[string]bool{
	"income":   true,
	"expense":  true,
	"transfer": true,
}

type TransactionHandler struct {
	transactionService service.TransactionService
}

func NewTransactionHandler(transactionService service.TransactionService) *TransactionHandler {
	return &TransactionHandler{transactionService: transactionService}
}

// getUserID extracts and parses the userId set by AuthMiddleware.
func getUserID(c *gin.Context) (uuid.UUID, bool) {
	v, exists := c.Get("userId")
	if !exists {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(v.(string))
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}

// handleServiceError maps common service layer errors to HTTP status codes.
func handleServiceError(c *gin.Context, err error) {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Code, dto.ErrorResponse(appErr.Message))
		return
	}

	msg := err.Error()
	if strings.Contains(msg, "not found") || strings.Contains(msg, "record not found") {
		c.JSON(http.StatusNotFound, dto.ErrorResponse(msg))
	} else if strings.Contains(msg, "unauthorized") || strings.Contains(msg, "forbidden") {
		c.JSON(http.StatusForbidden, dto.ErrorResponse(msg))
	} else if strings.Contains(msg, "invalid") || strings.Contains(msg, "required") || strings.Contains(msg, "must be") {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(msg))
	} else {
		slog.Error("Unhandled service error", "error", err, "path", c.Request.URL.Path, "method", c.Request.Method)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse("Internal server error"))
	}
}

// @Summary Create a new transaction
// @Tags Transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateTransactionRequest true "Create Transaction Request"
// @Success 201 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 401 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /transactions [post]
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}

	var req dto.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(err.Error()))
		return
	}

	transaction, err := h.transactionService.CreateTransaction(userID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse("Transaction created successfully", transaction))
}

// isValidDateParam checks whether s is in RFC3339 or YYYY-MM-DD format.
func isValidDateParam(s string) bool {
	if _, err := time.Parse(time.RFC3339, s); err == nil {
		return true
	}
	if _, err := time.Parse("2006-01-02", s); err == nil {
		return true
	}
	return false
}

// @Summary Get all transactions
// @Tags Transactions
// @Produce json
// @Security BearerAuth
// @Param page     query int    false "Page number (default: 1)"
// @Param limit    query int    false "Items per page (default: 10, max: 100)"
// @Param startDate query string false "Start date (RFC3339)"
// @Param endDate   query string false "End date (RFC3339)"
// @Param type      query string false "Transaction type: income|expense|transfer"
// @Param accountId query string false "Account UUID"
// @Param search    query string false "Search by note"
// @Success 200 {object} dto.Response
// @Failure 401 {object} dto.Response
// @Router /transactions [get]
func (h *TransactionHandler) GetTransactions(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}

	page, limit := dto.GetPaginationParams(c)

	// Validate & sanitize type filter — whitelist only
	typeFilter := c.Query("type")
	if typeFilter != "" && !allowedTransactionTypes[typeFilter] {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid type filter. Must be one of: income, expense, transfer"))
		return
	}

	// Validate accountId is a valid UUID if provided
	accountIDStr := c.Query("accountId")
	if accountIDStr != "" {
		if _, err := uuid.Parse(accountIDStr); err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid accountId format"))
			return
		}
	}

	startDate := strings.TrimSpace(c.Query("startDate"))
	if startDate == "undefined" || startDate == "null" {
		startDate = ""
	}
	if startDate != "" && !isValidDateParam(startDate) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid startDate format. Expected RFC3339 or YYYY-MM-DD"))
		return
	}

	endDate := strings.TrimSpace(c.Query("endDate"))
	if endDate == "undefined" || endDate == "null" {
		endDate = ""
	}
	if endDate != "" && !isValidDateParam(endDate) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid endDate format. Expected RFC3339 or YYYY-MM-DD"))
		return
	}

	filter := repository.TransactionFilter{
		StartDate: startDate,
		EndDate:   endDate,
		Type:      typeFilter,
		AccountID: accountIDStr,
		Search:    c.Query("search"),
	}

	transactions, total, err := h.transactionService.GetTransactions(userID, page, limit, filter)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse("Transactions retrieved successfully", transactions, page, limit, total))
}

// @Summary Get transaction by ID
// @Tags Transactions
// @Produce json
// @Security BearerAuth
// @Param id path string true "Transaction UUID"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 401 {object} dto.Response
// @Failure 404 {object} dto.Response
// @Router /transactions/{id} [get]
func (h *TransactionHandler) GetTransactionByID(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}

	transactionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid transaction ID format"))
		return
	}

	transaction, err := h.transactionService.GetTransactionByID(userID, transactionID)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse("Transaction retrieved successfully", transaction))
}

// @Summary Update transaction
// @Tags Transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Transaction UUID"
// @Param request body dto.TransactionRequest true "Update Transaction Request"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 401 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /transactions/{id} [put]
func (h *TransactionHandler) UpdateTransaction(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}

	transactionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid transaction ID format"))
		return
	}

	var req dto.TransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(err.Error()))
		return
	}

	transaction, err := h.transactionService.UpdateTransaction(userID, transactionID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse("Transaction updated successfully", transaction))
}

// @Summary Delete transaction
// @Tags Transactions
// @Produce json
// @Security BearerAuth
// @Param id path string true "Transaction UUID"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 401 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /transactions/{id} [delete]
func (h *TransactionHandler) DeleteTransaction(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}

	transactionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid transaction ID format"))
		return
	}

	if err := h.transactionService.DeleteTransaction(userID, transactionID); err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse("Transaction deleted successfully", nil))
}

// @Summary Get transaction summary (aggregated totals)
// @Description Returns income/expense totals and monthly breakdown computed in DB.
//
//	Designed to replace loading 1000 rows into the frontend for aggregation.
//
// @Tags Transactions
// @Produce json
// @Security BearerAuth
// @Param months query int false "Number of past months to include (default: 12)"
// @Success 200 {object} dto.Response
// @Router /transactions/summary [get]
func (h *TransactionHandler) GetSummary(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}

	months := 12
	if m := c.Query("months"); m != "" {
		if parsed, err := strconv.Atoi(m); err == nil && parsed > 0 && parsed <= 60 {
			months = parsed
		}
	}

	summary, err := h.transactionService.GetSummary(userID, months)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse("Summary retrieved successfully", summary))
}

// @Summary Get income/expense totals for a date range
// @Description Aggregates income and expense directly in DB for any arbitrary range.
//
//	Used by the frontend Overview/Statistics/Insights pages to avoid
//	loading all transactions into memory.
//
// @Tags Transactions
// @Produce json
// @Security BearerAuth
// @Param startDate query string true  "Start date (RFC3339 or YYYY-MM-DD)"
// @Param endDate   query string true  "End date   (RFC3339 or YYYY-MM-DD)"
// @Success 200 {object} dto.Response
// @Router /transactions/range-summary [get]
func (h *TransactionHandler) GetRangeSummary(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}

	startDate := strings.TrimSpace(c.Query("startDate"))
	endDate := strings.TrimSpace(c.Query("endDate"))
	if startDate == "" || endDate == "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("startDate and endDate are required"))
		return
	}
	if !isValidDateParam(startDate) || !isValidDateParam(endDate) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid date format. Expected RFC3339 or YYYY-MM-DD"))
		return
	}

	income, expense, err := h.transactionService.GetRangeSummary(userID, startDate, endDate)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse("Range summary retrieved successfully", dto.RangeSummaryResponse{
		Income:  income,
		Expense: expense,
		NetFlow: income - expense,
	}))
}

// @Summary Get category-level aggregation for a date range
// @Description Returns income/expense totals grouped by category, computed in DB.
//
//	Used by Statistics and Insights pages.
//
// @Tags Transactions
// @Produce json
// @Security BearerAuth
// @Param startDate query string false "Start date (RFC3339 or YYYY-MM-DD)"
// @Param endDate   query string false "End date   (RFC3339 or YYYY-MM-DD)"
// @Param type      query string false "Filter by type: income|expense"
// @Success 200 {object} dto.Response
// @Router /transactions/category-agg [get]
func (h *TransactionHandler) GetCategoryAggregation(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}

	startDate := strings.TrimSpace(c.Query("startDate"))
	endDate := strings.TrimSpace(c.Query("endDate"))
	txType := strings.TrimSpace(c.Query("type"))

	if startDate == "" {
		startDate = "2000-01-01"
	} else if !isValidDateParam(startDate) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid startDate format. Expected RFC3339 or YYYY-MM-DD"))
		return
	}
	if endDate == "" {
		endDate = time.Now().Format("2006-01-02T15:04:05Z07:00")
	} else if !isValidDateParam(endDate) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid endDate format. Expected RFC3339 or YYYY-MM-DD"))
		return
	}
	if txType != "" && txType != "income" && txType != "expense" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("type must be income or expense"))
		return
	}

	result, err := h.transactionService.GetCategoryAggregation(userID, startDate, endDate, txType)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse("Category aggregation retrieved", result))
}
