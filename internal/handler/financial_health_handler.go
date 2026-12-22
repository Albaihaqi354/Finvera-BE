package handler

import (
	"net/http"

	"finvera-be/internal/dto"
	"finvera-be/internal/service"

	"github.com/gin-gonic/gin"
)

type FinancialHealthHandler struct {
	svc service.FinancialHealthService
}

func NewFinancialHealthHandler(svc service.FinancialHealthService) *FinancialHealthHandler {
	return &FinancialHealthHandler{svc: svc}
}

// @Summary Get financial health ratios
// @Tags Financial Health
// @Produce json
// @Security BearerAuth
// @Param year query int false "Year (default: current year)"
// @Success 200 {object} dto.Response
// @Router /financial-health [get]
func (h *FinancialHealthHandler) GetHealth(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	year := parseYearQuery(c)
	health, err := h.svc.GetHealth(userID, year)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse("Financial health retrieved successfully", health))
}
