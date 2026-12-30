package handler

import (
	"net/http"

	"finvera-be/internal/dto"
	"finvera-be/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TemplateHandler struct {
	svc service.TemplateService
}

func NewTemplateHandler(svc service.TemplateService) *TemplateHandler {
	return &TemplateHandler{svc: svc}
}

// @Summary Create a template
// @Tags Templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateTemplateRequest true "Create Template"
// @Success 201 {object} dto.Response
// @Router /templates [post]
func (h *TemplateHandler) CreateTemplate(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	var req dto.CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(err.Error()))
		return
	}
	t, err := h.svc.CreateTemplate(userID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.SuccessResponse("Template created successfully", t))
}

// @Summary List templates
// @Tags Templates
// @Produce json
// @Security BearerAuth
// @Param page  query int false "Page (default 1)"
// @Param limit query int false "Limit (default 50)"
// @Success 200 {object} dto.Response
// @Router /templates [get]
func (h *TemplateHandler) GetTemplates(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	page, limit := dto.GetPaginationParams(c)
	if limit == 10 {
		limit = 50
	}
	templates, total, err := h.svc.GetTemplates(userID, page, limit)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse("Templates retrieved successfully", templates, page, limit, total))
}

// @Summary Get template by ID
// @Tags Templates
// @Produce json
// @Security BearerAuth
// @Param id path string true "Template UUID"
// @Success 200 {object} dto.Response
// @Router /templates/{id} [get]
func (h *TemplateHandler) GetTemplateByID(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	templateID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid template ID"))
		return
	}
	t, err := h.svc.GetTemplateByID(userID, templateID)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse("Template retrieved successfully", t))
}

// @Summary Update a template
// @Tags Templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id      path string                   true "Template UUID"
// @Param request body dto.UpdateTemplateRequest true "Update Template"
// @Success 200 {object} dto.Response
// @Router /templates/{id} [put]
func (h *TemplateHandler) UpdateTemplate(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	templateID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid template ID"))
		return
	}
	var req dto.UpdateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse(err.Error()))
		return
	}
	t, err := h.svc.UpdateTemplate(userID, templateID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse("Template updated successfully", t))
}

// @Summary Delete a template
// @Tags Templates
// @Produce json
// @Security BearerAuth
// @Param id path string true "Template UUID"
// @Success 200 {object} dto.Response
// @Router /templates/{id} [delete]
func (h *TemplateHandler) DeleteTemplate(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse("Invalid or missing user ID in token"))
		return
	}
	templateID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("Invalid template ID"))
		return
	}
	if err := h.svc.DeleteTemplate(userID, templateID); err != nil {
		handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse("Template deleted successfully", nil))
}
