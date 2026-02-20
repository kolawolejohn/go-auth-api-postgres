package user

import (
	"errors"
	"net/http"
	"strconv"

	"go_auth_pg/internal/audit"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
	audit   *audit.Repo
}

func NewHandler(service *Service, auditRepo *audit.Repo) *Handler {
	return &Handler{service: service, audit: auditRepo}
}

func (h *Handler) Me(c *gin.Context) {
	v, ok := c.Get("auth.userId")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "missing user in context",
		})
		return
	}

	userID, ok := v.(string)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user in context",
		})
		return
	}

	user, err := h.service.Me(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *Handler) UpdateMe(c *gin.Context) {
	v, ok := c.Get("auth.userId")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "missing user in context",
		})
		return
	}

	userID, ok := v.(string)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user in context",
		})
		return
	}

	var input SelfUpdateInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid json body",
		})
		return
	}

	user, err := h.service.UpdateSelf(c.Request.Context(), userID, input)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrInvalidID) {
			status = http.StatusBadRequest
		} else if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}

		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *Handler) ListUsers(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid page parameter",
		})
		return
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid limit parameter",
		})
		return
	}

	users, err := h.service.ListUsers(c.Request.Context(), page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, users)
}

func (h *Handler) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "missing id parameter",
		})
		return
	}

	var input UserUpdateInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid json body",
		})
		return
	}

	user, err := h.service.UpdateUser(c.Request.Context(), id, input)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrInvalidID) {
			status = http.StatusBadRequest
		} else if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}

		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	if h.audit != nil {
		actorIDStr, _ := c.Get("auth.userId")
		actorRole, _ := c.Get("auth.role")

		var actorIDPtr *int64

		if s, ok := actorIDStr.(string); ok && s != "" {
			if v, err := strconv.ParseInt(s, 10, 64); err == nil {
				actorIDPtr = &v
			}
		}

		roleStr := ""
		if r, ok := actorRole.(string); ok {
			roleStr = r
		}

		metadata := map[string]any{
			"updated_fields": updatedFieldsFromInput(input),
		}

		_ = h.audit.Log(c.Request.Context(), audit.Entry{
			Action:     "user.update",
			ActorID:    actorIDPtr,
			ActorRole:  roleStr,
			TargetType: "user",
			TargetID:   id,
			Metadata:   metadata,
		})
	}

	c.JSON(http.StatusOK, user)
}

func (h *Handler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "missing id parameter",
		})
		return
	}

	err := h.service.DeleteUser(c.Request.Context(), id)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrInvalidID) {
			status = http.StatusBadRequest
		} else if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}

		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	if h.audit != nil {
		actorIDStr, _ := c.Get("auth.userId")
		actorRole, _ := c.Get("auth.role")

		var actorIDPtr *int64

		if s, ok := actorIDStr.(string); ok && s != "" {
			if v, err := strconv.ParseInt(s, 10, 64); err == nil {
				actorIDPtr = &v
			}
		}

		roleStr := ""
		if r, ok := actorRole.(string); ok {
			roleStr = r
		}

		_ = h.audit.Log(c.Request.Context(), audit.Entry{
			Action:     "user.delete",
			ActorID:    actorIDPtr,
			ActorRole:  roleStr,
			TargetType: "user",
			TargetID:   id,
			Metadata:   nil,
		})
	}

	c.Status(http.StatusNoContent)
}

func updatedFieldsFromInput(input UserUpdateInput) []string {
	fields := []string{}

	if input.Name != nil {
		fields = append(fields, "name")
	}
	if input.Role != nil {
		fields = append(fields, "role")
	}

	return fields
}
