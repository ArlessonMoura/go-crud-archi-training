package user

import (
	"net/http"

	"github.com/ArlessonMoura/go-crud-archi-training/dto"
	"github.com/gin-gonic/gin"
)


type Handler struct {
	userService IUserService
}

func NewHandler(userService IUserService) *Handler {
	return &Handler{userService: userService}
}

func (h *Handler) List(c *gin.Context) {
	ctx := c.Request.Context()

	query, err := NewUserQueryParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = query // preparado para paginação futura

	requesterID := c.GetString("userID")
	role := UserRole(c.GetString("role"))

	users, err := h.userService.List(ctx, requesterID, role)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}

func (h *Handler) GetByID(c *gin.Context) {
	ctx := c.Request.Context()

	param := UserPathParam{
		ID: c.Param("id"),
	}
	if err := param.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	requesterID := c.GetString("userID")
	role := UserRole(c.GetString("role"))

	userDTO, err := h.userService.GetByID(
		ctx,
		param.ID,
		requesterID,
		role,
	)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, userDTO)
}

func (h *Handler) Create(c *gin.Context) {
	ctx := c.Request.Context()

	var input dto.CreateUserDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := h.userService.Create(ctx, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": userID})
}

func (h *Handler) Update(c *gin.Context) {
	ctx := c.Request.Context()

	param := UserPathParam{ID: c.Param("id")}
	if err := param.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var input dto.UpdateUserDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	requesterID := c.GetString("userID")
	role := UserRole(c.GetString("role"))

	if err := h.userService.Update(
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

	param := UserPathParam{ID: c.Param("id")}
	if err := param.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	requesterID := c.GetString("userID")
	role := UserRole(c.GetString("role"))

	if err := h.userService.Delete(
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
