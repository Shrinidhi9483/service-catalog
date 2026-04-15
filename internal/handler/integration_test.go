package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/shrinidhi/service-catalog/internal/handler"
	"github.com/shrinidhi/service-catalog/internal/models"
	"github.com/shrinidhi/service-catalog/internal/repository"
	"github.com/shrinidhi/service-catalog/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func setupIntegration(t *testing.T) (*echo.Echo, *handler.ServiceHandler) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.Service{}, &models.Version{}))

	repo := repository.NewServiceRepository(db)
	svc := service.NewServiceService(repo, nil)
	h := handler.NewServiceHandler(svc)

	e := echo.New()
	api := e.Group("/api/v1")
	api.GET("/services", h.ListServices)
	api.GET("/services/:id", h.GetService)
	api.GET("/services/:id/versions", h.GetServiceVersions)
	api.POST("/services", h.CreateService)
	api.PUT("/services/:id", h.UpdateService)
	api.DELETE("/services/:id", h.DeleteService)
	api.POST("/services/:id/versions", h.CreateServiceVersion)

	return e, h
}

func TestIntegration_CRUD_Flow(t *testing.T) {
	e, _ := setupIntegration(t)

	// 1. Create a service
	body := `{"name":"Integration Test Service","description":"Full stack test"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/services", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusCreated, rec.Code)

	var created models.Service
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	assert.Equal(t, "Integration Test Service", created.Name)
	assert.NotEmpty(t, created.ID)

	// 2. Get the service
	req = httptest.NewRequest(http.MethodGet, "/api/v1/services/"+created.ID.String(), nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	var fetched models.Service
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &fetched))
	assert.Equal(t, created.ID, fetched.ID)

	// 3. Add a version
	verBody := `{"version":"1.0.0","changelog":"first release"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/services/"+created.ID.String()+"/versions", strings.NewReader(verBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusCreated, rec.Code)

	// 4. Get versions
	req = httptest.NewRequest(http.MethodGet, "/api/v1/services/"+created.ID.String()+"/versions", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	var versions []models.Version
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &versions))
	assert.Len(t, versions, 1)
	assert.Equal(t, "1.0.0", versions[0].Version)

	// 5. Update the service
	updateBody := `{"name":"Updated Service","description":"Updated desc"}`
	req = httptest.NewRequest(http.MethodPut, "/api/v1/services/"+created.ID.String(), strings.NewReader(updateBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	// 6. Verify update
	req = httptest.NewRequest(http.MethodGet, "/api/v1/services/"+created.ID.String(), nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	var updated models.Service
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &updated))
	assert.Equal(t, "Updated Service", updated.Name)

	// 7. List services (with search)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/services?search=updated", nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	var listResp models.PaginatedResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listResp))
	assert.Equal(t, int64(1), listResp.Total)

	// 8. Delete the service
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/services/"+created.ID.String(), nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNoContent, rec.Code)

	// 9. Verify deletion
	req = httptest.NewRequest(http.MethodGet, "/api/v1/services/"+created.ID.String(), nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestIntegration_Pagination(t *testing.T) {
	e, _ := setupIntegration(t)

	// Create 5 services
	for i := 0; i < 5; i++ {
		body := `{"name":"Service ` + string(rune('A'+i)) + `","description":"test"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/services", strings.NewReader(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		require.Equal(t, http.StatusCreated, rec.Code)
	}

	// Page 1 of size 2
	req := httptest.NewRequest(http.MethodGet, "/api/v1/services?page=1&page_size=2", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp models.PaginatedResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, int64(5), resp.Total)
	assert.Equal(t, 3, resp.TotalPages)
	assert.Equal(t, 1, resp.Page)
}

func TestIntegration_Search(t *testing.T) {
	e, _ := setupIntegration(t)

	services := []string{
		`{"name":"Locate Us","description":"Find our locations"}`,
		`{"name":"Contact Us","description":"Get in touch"}`,
		`{"name":"FX Rates","description":"Foreign exchange"}`,
	}
	for _, body := range services {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/services", strings.NewReader(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		require.Equal(t, http.StatusCreated, rec.Code)
	}

	// Search for "us" — should match "Locate Us" and "Contact Us"
	req := httptest.NewRequest(http.MethodGet, "/api/v1/services?search=us", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp models.PaginatedResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, int64(2), resp.Total)
}
