package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/shrinidhi/service-catalog/internal/handler"
	"github.com/shrinidhi/service-catalog/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/context"
)

// --- Mock Service ---

type MockServiceService struct {
	mock.Mock
}

func (m *MockServiceService) List(ctx context.Context, filter models.ServiceFilter) (*models.PaginatedResponse, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PaginatedResponse), args.Error(1)
}

func (m *MockServiceService) GetByID(ctx context.Context, id uuid.UUID) (*models.Service, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Service), args.Error(1)
}

func (m *MockServiceService) GetVersions(ctx context.Context, serviceID uuid.UUID) ([]models.Version, error) {
	args := m.Called(ctx, serviceID)
	return args.Get(0).([]models.Version), args.Error(1)
}

func (m *MockServiceService) Create(ctx context.Context, svc *models.Service) error {
	args := m.Called(ctx, svc)
	return args.Error(0)
}

func (m *MockServiceService) Update(ctx context.Context, svc *models.Service) error {
	args := m.Called(ctx, svc)
	return args.Error(0)
}

func (m *MockServiceService) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockServiceService) CreateVersion(ctx context.Context, v *models.Version) error {
	args := m.Called(ctx, v)
	return args.Error(0)
}

// --- Tests ---

func TestListServices(t *testing.T) {
	e := echo.New()
	mockSvc := new(MockServiceService)
	h := handler.NewServiceHandler(mockSvc)

	expected := &models.PaginatedResponse{
		Data:       []models.Service{{Name: "Test"}},
		Total:      1,
		Page:       1,
		PageSize:   12,
		TotalPages: 1,
	}

	mockSvc.On("List", mock.Anything, mock.AnythingOfType("models.ServiceFilter")).Return(expected, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/services?page=1&page_size=12", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h.ListServices(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp models.PaginatedResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, int64(1), resp.Total)
}

func TestGetService(t *testing.T) {
	e := echo.New()
	mockSvc := new(MockServiceService)
	h := handler.NewServiceHandler(mockSvc)

	id := uuid.New()
	expected := &models.Service{ID: id, Name: "Found"}
	mockSvc.On("GetByID", mock.Anything, id).Return(expected, nil)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/services/:id")
	c.SetParamNames("id")
	c.SetParamValues(id.String())

	err := h.GetService(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestGetService_InvalidID(t *testing.T) {
	e := echo.New()
	mockSvc := new(MockServiceService)
	h := handler.NewServiceHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/services/:id")
	c.SetParamNames("id")
	c.SetParamValues("not-a-uuid")

	err := h.GetService(c)
	assert.Error(t, err)

	httpErr, ok := err.(*echo.HTTPError)
	require.True(t, ok)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)
}

func TestCreateService(t *testing.T) {
	e := echo.New()
	mockSvc := new(MockServiceService)
	h := handler.NewServiceHandler(mockSvc)

	mockSvc.On("Create", mock.Anything, mock.AnythingOfType("*models.Service")).Return(nil)

	body := `{"name":"New Service","description":"Test desc"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/services", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h.CreateService(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, rec.Code)
}

func TestCreateService_MissingName(t *testing.T) {
	e := echo.New()
	mockSvc := new(MockServiceService)
	h := handler.NewServiceHandler(mockSvc)

	body := `{"description":"No name"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/services", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := h.CreateService(c)
	assert.Error(t, err)

	httpErr, ok := err.(*echo.HTTPError)
	require.True(t, ok)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)
}

func TestDeleteService(t *testing.T) {
	e := echo.New()
	mockSvc := new(MockServiceService)
	h := handler.NewServiceHandler(mockSvc)

	id := uuid.New()
	mockSvc.On("Delete", mock.Anything, id).Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/services/:id")
	c.SetParamNames("id")
	c.SetParamValues(id.String())

	err := h.DeleteService(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestGetServiceVersions(t *testing.T) {
	e := echo.New()
	mockSvc := new(MockServiceService)
	h := handler.NewServiceHandler(mockSvc)

	id := uuid.New()
	versions := []models.Version{
		{Version: "1.0.0"},
		{Version: "2.0.0"},
	}
	mockSvc.On("GetVersions", mock.Anything, id).Return(versions, nil)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/api/v1/services/:id/versions")
	c.SetParamNames("id")
	c.SetParamValues(id.String())

	err := h.GetServiceVersions(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
}
