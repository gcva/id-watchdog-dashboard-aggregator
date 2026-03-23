package handler

import (
	"context"
	"errors"
	"id-watchdog-dashboard-aggregator/internal/client"
	"id-watchdog-dashboard-aggregator/internal/model"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type DashboardService interface {
	GetAggregatedResponse(ctx context.Context, id int) (*model.AggregatedResponse, error)
}

type DashboardHandler struct {
	service DashboardService
}

func NewDashboardHandler(service DashboardService) *DashboardHandler {
	return &DashboardHandler{service: service}
}

func (h *DashboardHandler) GetDashboardInfo(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be a number"})
		return
	}

	response, err := h.service.GetAggregatedResponse(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, client.ErrInvalidUserID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "upstream request timed out"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}
