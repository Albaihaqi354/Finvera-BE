package handler

import (
	"net/http"
	"strconv"
	"time"

	"finvera-be/internal/dto"
	"finvera-be/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BudgetHandler struct {
	svc service.BudgetService
}

func NewBudgetHandler(svc service.BudgetService) *BudgetHandler {
	return &BudgetHandler{svc: svc}
}

func currentYear() int { return time.Now().Year() }

func parseYearQuery(c *gin.Context) int {
	y, err := strconv.Atoi(c.DefaultQuery("year", strconv.Itoa(currentYear())))
	if err != nil || y < 2000 || y > 2200 {
		return currentYear()
	}
	return y
}

// @Summary Create a budget for a category
// @Tags Budgets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateBudgetRequest true "Create Budget"
// @Success 201 {object} dto.Response
// @Router /budgets [post]
func (h *BudgetHandler) CreateBudget(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	var req dto.CreateBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(err.Error()))
		return
	}
	budget, err := h.svc.CreateBudget(userID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.SuccessResponse("Budget created successfully", budget))
}

// @Summary List budgets for a year
// @Tags Budgets
// @Produce json
// @Security BearerAuth
// @Param year query int false "Year (default: current year)"
// @Success 200 {object} dto.Response
// @Router /budgets [get]
func (h *BudgetHandler) GetBudgets(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	year := parseYearQuery(c)
	budgets, err := h.svc.GetBudgets(userID, year)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse("Budgets retrieved successfully", budgets))
}

// @Summary Budget vs actual summary for a year
// @Tags Budgets
// @Produce json
// @Security BearerAuth
// @Param year query int false "Year (default: current year)"
// @Success 200 {object} dto.Response
// @Router /budgets/summary [get]
func (h *BudgetHandler) GetSummary(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	year := parseYearQuery(c)
	summary, err := h.svc.GetSummary(userID, year)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse("Budget summary retrieved successfully", summary))
}

// @Summary Update a budget
// @Tags Budgets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id      path string               true "Budget UUID"
// @Param request body dto.UpdateBudgetRequest true "Update Budget"
// @Success 200 {object} dto.Response
// @Router /budgets/{id} [put]
func (h *BudgetHandler) UpdateBudget(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	budgetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid budget ID"))
		return
	}
	var req dto.UpdateBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(err.Error()))
		return
	}
	budget, err := h.svc.UpdateBudget(userID, budgetID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse("Budget updated successfully", budget))
}

// @Summary Delete a budget
// @Tags Budgets
// @Produce json
// @Security BearerAuth
// @Param id path string true "Budget UUID"
// @Success 200 {object} dto.Response
// @Router /budgets/{id} [delete]
func (h *BudgetHandler) DeleteBudget(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	budgetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid budget ID"))
		return
	}
	if err := h.svc.DeleteBudget(userID, budgetID); err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse("Budget deleted successfully", nil))
}
