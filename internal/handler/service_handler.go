package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/shrinidhi/service-catalog/internal/models"
	"github.com/shrinidhi/service-catalog/internal/service"
)

// ServiceHandler holds REST handler methods.
type ServiceHandler struct {
	svc service.ServiceService
}

// NewServiceHandler creates a new handler.
func NewServiceHandler(svc service.ServiceService) *ServiceHandler {
	return &ServiceHandler{svc: svc}
}

// ListServices godoc
// @Summary      List services
// @Description  Returns paginated list of services with optional search, sorting
// @Tags         services
// @Accept       json
// @Produce      json
// @Param        search   query string false "Search by name or description"
// @Param        sort_by  query string false "Sort column (name, created_at, updated_at)"
// @Param        sort_dir query string false "Sort direction (asc, desc)"
// @Param        page     query int    false "Page number" default(1)
// @Param        page_size query int   false "Page size" default(12)
// @Success      200 {object} models.PaginatedResponse
// @Router       /api/v1/services [get]
func (h *ServiceHandler) ListServices(c echo.Context) error {
	var filter models.ServiceFilter
	if err := c.Bind(&filter); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid query parameters")
	}

	result, err := h.svc.List(c.Request().Context(), filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, result)
}

// GetService godoc
// @Summary      Get a service
// @Description  Returns a single service by ID including its versions
// @Tags         services
// @Produce      json
// @Param        id path string true "Service UUID"
// @Success      200 {object} models.Service
// @Failure      404 {object} map[string]interface{}
// @Router       /api/v1/services/{id} [get]
func (h *ServiceHandler) GetService(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid service ID")
	}

	svc, err := h.svc.GetByID(c.Request().Context(), id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "service not found")
	}
	return c.JSON(http.StatusOK, svc)
}

// GetServiceVersions godoc
// @Summary      Get service versions
// @Description  Returns all versions for a given service
// @Tags         services
// @Produce      json
// @Param        id path string true "Service UUID"
// @Success      200 {array} models.Version
// @Failure      404 {object} map[string]interface{}
// @Router       /api/v1/services/{id}/versions [get]
func (h *ServiceHandler) GetServiceVersions(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid service ID")
	}

	versions, err := h.svc.GetVersions(c.Request().Context(), id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, versions)
}

// CreateService godoc
// @Summary      Create a service
// @Description  Creates a new service in the catalog
// @Tags         services
// @Accept       json
// @Produce      json
// @Param        body body models.Service true "Service payload"
// @Success      201 {object} models.Service
// @Failure      400 {object} map[string]interface{}
// @Security     BearerAuth
// @Router       /api/v1/services [post]
func (h *ServiceHandler) CreateService(c echo.Context) error {
	var svc models.Service
	if err := c.Bind(&svc); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if svc.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}

	if err := h.svc.Create(c.Request().Context(), &svc); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusCreated, svc)
}

// UpdateService godoc
// @Summary      Update a service
// @Description  Updates an existing service
// @Tags         services
// @Accept       json
// @Produce      json
// @Param        id   path string true "Service UUID"
// @Param        body body models.Service true "Service payload"
// @Success      200 {object} models.Service
// @Failure      400 {object} map[string]interface{}
// @Security     BearerAuth
// @Router       /api/v1/services/{id} [put]
func (h *ServiceHandler) UpdateService(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid service ID")
	}

	var svc models.Service
	if err := c.Bind(&svc); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	svc.ID = id

	if err := h.svc.Update(c.Request().Context(), &svc); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, svc)
}

// DeleteService godoc
// @Summary      Delete a service
// @Description  Soft-deletes a service from the catalog
// @Tags         services
// @Param        id path string true "Service UUID"
// @Success      204
// @Failure      400 {object} map[string]interface{}
// @Security     BearerAuth
// @Router       /api/v1/services/{id} [delete]
func (h *ServiceHandler) DeleteService(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid service ID")
	}

	if err := h.svc.Delete(c.Request().Context(), id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.NoContent(http.StatusNoContent)
}

// CreateServiceVersion godoc
// @Summary      Create a service version
// @Description  Adds a new version to a service
// @Tags         services
// @Accept       json
// @Produce      json
// @Param        id   path string true "Service UUID"
// @Param        body body models.Version true "Version payload"
// @Success      201 {object} models.Version
// @Failure      400 {object} map[string]interface{}
// @Security     BearerAuth
// @Router       /api/v1/services/{id}/versions [post]
func (h *ServiceHandler) CreateServiceVersion(c echo.Context) error {
	serviceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid service ID")
	}

	var version models.Version
	if err := c.Bind(&version); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	version.ServiceID = serviceID

	if version.Version == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "version string is required")
	}

	if err := h.svc.CreateVersion(c.Request().Context(), &version); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusCreated, version)
}
