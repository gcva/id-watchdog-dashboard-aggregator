package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"id-watchdog-dashboard-aggregator/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// --- Mock ---

type mockDashboardService struct {
	response *model.AggregatedResponse
	err      error
}

func (m *mockDashboardService) GetAggregatedResponse(_ context.Context, _ int) (*model.AggregatedResponse, error) {
	return m.response, m.err
}

func setupRouter(svc DashboardService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewDashboardHandler(svc)
	r.GET("/dashboard/:id", h.GetDashboardInfo)
	return r
}

// --- Tests ---

func TestGetDashboardInfo_Success(t *testing.T) {
	task := "Do something"
	svc := &mockDashboardService{
		response: &model.AggregatedResponse{
			ID:               1,
			FullName:         "Terry Medhurst",
			Status:           "Rookie",
			PendingTaskCount: 1,
			NextUrgentTask:   &task,
		},
	}

	r := setupRouter(svc)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/dashboard/1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Terry Medhurst")
}

func TestGetDashboardInfo_InvalidIDNotANumber(t *testing.T) {
	r := setupRouter(&mockDashboardService{})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/dashboard/abc", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "id must be a number")
}

func TestGetDashboardInfo_ServiceError(t *testing.T) {
	svc := &mockDashboardService{err: errors.New("something went wrong")}

	r := setupRouter(svc)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/dashboard/1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "something went wrong")
}
