package repository

import (
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/shrinidhi/service-catalog/internal/models"
	"gorm.io/gorm"
)

// ServiceRepository defines the data-access interface for services.
type ServiceRepository interface {
	List(filter models.ServiceFilter) (*models.PaginatedResponse, error)
	GetByID(id uuid.UUID) (*models.Service, error)
	GetVersions(serviceID uuid.UUID) ([]models.Version, error)
	Create(service *models.Service) error
	Update(service *models.Service) error
	Delete(id uuid.UUID) error
	CreateVersion(version *models.Version) error
}

type serviceRepository struct {
	db *gorm.DB
}

// NewServiceRepository creates a new repository backed by GORM.
func NewServiceRepository(db *gorm.DB) ServiceRepository {
	return &serviceRepository{db: db}
}

var allowedSortColumns = map[string]bool{
	"name":       true,
	"created_at": true,
	"updated_at": true,
}

func (r *serviceRepository) List(filter models.ServiceFilter) (*models.PaginatedResponse, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 12
	}

	query := r.db.Model(&models.Service{})

	// Search filter
	if filter.Search != "" {
		search := "%" + strings.ToLower(filter.Search) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", search, search)
	}

	// Count total before pagination
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("counting services: %w", err)
	}

	// Sorting — only allow known columns to prevent SQL injection
	sortBy := "name"
	if allowedSortColumns[filter.SortBy] {
		sortBy = filter.SortBy
	}
	sortDir := "asc"
	if strings.EqualFold(filter.SortDir, "desc") {
		sortDir = "desc"
	}
	query = query.Order(sortBy + " " + sortDir)

	// Pagination
	offset := (filter.Page - 1) * filter.PageSize
	var services []models.Service
	if err := query.Preload("Versions").Offset(offset).Limit(filter.PageSize).Find(&services).Error; err != nil {
		return nil, fmt.Errorf("listing services: %w", err)
	}

	totalPages := int(math.Ceil(float64(total) / float64(filter.PageSize)))

	return &models.PaginatedResponse{
		Data:       services,
		Total:      total,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (r *serviceRepository) GetByID(id uuid.UUID) (*models.Service, error) {
	var svc models.Service
	if err := r.db.Preload("Versions").First(&svc, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &svc, nil
}

func (r *serviceRepository) GetVersions(serviceID uuid.UUID) ([]models.Version, error) {
	var versions []models.Version
	if err := r.db.Where("service_id = ?", serviceID).Order("created_at desc").Find(&versions).Error; err != nil {
		return nil, err
	}
	return versions, nil
}

func (r *serviceRepository) Create(service *models.Service) error {
	return r.db.Create(service).Error
}

func (r *serviceRepository) Update(service *models.Service) error {
	return r.db.Save(service).Error
}

func (r *serviceRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Service{}, "id = ?", id).Error
}

func (r *serviceRepository) CreateVersion(version *models.Version) error {
	return r.db.Create(version).Error
}
