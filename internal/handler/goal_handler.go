package handler

import (
	"net/http"

	"finvera-be/internal/dto"
	"finvera-be/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GoalHandler struct {
	svc service.GoalService
}

func NewGoalHandler(svc service.GoalService) *GoalHandler {
	return &GoalHandler{svc: svc}
}

// @Summary Create a financial goal
// @Tags Goals
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateGoalRequest true "Create Goal"
// @Success 201 {object} dto.Response
// @Router /goals [post]
func (h *GoalHandler) CreateGoal(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	var req dto.CreateGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(err.Error()))
		return
	}
	goal, err := h.svc.CreateGoal(userID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.SuccessResponse("Goal created successfully", goal))
}

// @Summary List financial goals
// @Tags Goals
// @Produce json
// @Security BearerAuth
// @Param status query string false "Filter by status: active|completed|cancelled"
// @Param page   query int    false "Page (default 1)"
// @Param limit  query int    false "Limit (default 50)"
// @Success 200 {object} dto.Response
// @Router /goals [get]
func (h *GoalHandler) GetGoals(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	page, limit := dto.GetPaginationParams(c)
	if limit == 10 {
		limit = 50 // sensible default for goals
	}
	status := c.Query("status")
	if status != "" && status != "active" && status != "completed" && status != "cancelled" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("status must be active, completed, or cancelled"))
		return
	}
	goals, total, err := h.svc.GetGoals(userID, page, limit, status)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse("Goals retrieved successfully", goals, page, limit, total))
}

// @Summary Get goal by ID
// @Tags Goals
// @Produce json
// @Security BearerAuth
// @Param id path string true "Goal UUID"
// @Success 200 {object} dto.Response
// @Router /goals/{id} [get]
func (h *GoalHandler) GetGoalByID(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	goalID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid goal ID"))
		return
	}
	goal, err := h.svc.GetGoalByID(userID, goalID)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse("Goal retrieved successfully", goal))
}

// @Summary Update a financial goal
// @Tags Goals
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id      path string              true "Goal UUID"
// @Param request body dto.UpdateGoalRequest true "Update Goal"
// @Success 200 {object} dto.Response
// @Router /goals/{id} [put]
func (h *GoalHandler) UpdateGoal(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	goalID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid goal ID"))
		return
	}
	var req dto.UpdateGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(err.Error()))
		return
	}
	goal, err := h.svc.UpdateGoal(userID, goalID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse("Goal updated successfully", goal))
}

// @Summary Deposit or withdraw from a goal
// @Tags Goals
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id      path string                true "Goal UUID"
// @Param request body dto.DepositGoalRequest true "Amount to add (positive) or subtract (negative)"
// @Success 200 {object} dto.Response
// @Router /goals/{id}/deposit [patch]
func (h *GoalHandler) DepositGoal(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	goalID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid goal ID"))
		return
	}
	var req dto.DepositGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(err.Error()))
		return
	}
	goal, err := h.svc.DepositGoal(userID, goalID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse("Goal updated successfully", goal))
}

// @Summary Delete a financial goal
// @Tags Goals
// @Produce json
// @Security BearerAuth
// @Param id path string true "Goal UUID"
// @Success 200 {object} dto.Response
// @Router /goals/{id} [delete]
func (h *GoalHandler) DeleteGoal(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	goalID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid goal ID"))
		return
	}
	if err := h.svc.DeleteGoal(userID, goalID); err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse("Goal deleted successfully", nil))
}
