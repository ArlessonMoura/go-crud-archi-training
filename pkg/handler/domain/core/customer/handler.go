package customer

import (
	"net/http"

	"github.com/ArlessonMoura/go-crud-archi-training/dto"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	customerService ICustomerService
}

func NewHandler(customerService ICustomerService) *Handler {
	return &Handler{customerService: customerService}
}

func (h *Handler) List(c *gin.Context) {
	ctx := c.Request.Context()

	query, err := NewCustomerQueryParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = query // reservado para paginação/filtros futuros

	requesterID := c.GetString("userID")
	role := UserRole(c.GetString("role"))

	customers, err := h.customerService.List(ctx, requesterID, role)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, customers)
}

func (h *Handler) GetByID(c *gin.Context) {
	ctx := c.Request.Context()

	param := CustomerPathParam{ID: c.Param("id")}
	if err := param.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	requesterID := c.GetString("userID")
	role := UserRole(c.GetString("role"))

	customer, err := h.customerService.GetByID(
		ctx,
		param.ID,
		requesterID,
		role,
	)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, customer)
}

func (h *Handler) Create(c *gin.Context) {
	ctx := c.Request.Context()

	var input dto.CreateCustomerDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	requesterID := c.GetString("userID")
	role := UserRole(c.GetString("role"))

	customerID, err := h.customerService.Create(
		ctx,
		input,
		requesterID,
		role,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": customerID})
}

func (h *Handler) Update(c *gin.Context) {
	ctx := c.Request.Context()

	param := CustomerPathParam{ID: c.Param("id")}
	if err := param.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var input dto.UpdateCustomerDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	requesterID := c.GetString("userID")
	role := UserRole(c.GetString("role"))

	if err := h.customerService.Update(
		ctx,
		param.ID,
		input,
		requesterID,
		role,
	); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) Delete(c *gin.Context) {
	ctx := c.Request.Context()

	param := CustomerPathParam{ID: c.Param("id")}
	if err := param.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	requesterID := c.GetString("userID")
	role := UserRole(c.GetString("role"))

	if err := h.customerService.Delete(
		ctx,
		param.ID,
		requesterID,
		role,
	); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
