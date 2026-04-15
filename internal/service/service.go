package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shrinidhi/service-catalog/internal/cache"
	"github.com/shrinidhi/service-catalog/internal/models"
	"github.com/shrinidhi/service-catalog/internal/repository"
)

const (
	cacheTTL       = 5 * time.Minute
	cacheKeyPrefix = "svc:"
)

// ServiceService defines the business-logic interface.
type ServiceService interface {
	List(ctx context.Context, filter models.ServiceFilter) (*models.PaginatedResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Service, error)
	GetVersions(ctx context.Context, serviceID uuid.UUID) ([]models.Version, error)
	Create(ctx context.Context, svc *models.Service) error
	Update(ctx context.Context, svc *models.Service) error
	Delete(ctx context.Context, id uuid.UUID) error
	CreateVersion(ctx context.Context, version *models.Version) error
}

type serviceService struct {
	repo  repository.ServiceRepository
	cache cache.Cache
}

// NewServiceService creates a new service layer instance.
func NewServiceService(repo repository.ServiceRepository, cache cache.Cache) ServiceService {
	return &serviceService{repo: repo, cache: cache}
}

func (s *serviceService) List(ctx context.Context, filter models.ServiceFilter) (*models.PaginatedResponse, error) {
	// Always fetch from DB to ensure pagination consistency.
	// Caching paginated results causes data inconsistency (stale totals, duplicate/missing results).
	// Individual services are still cached via GetByID for performance.
	resp, err := s.repo.List(filter)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *serviceService) GetByID(ctx context.Context, id uuid.UUID) (*models.Service, error) {
	cacheKey := cacheKeyPrefix + id.String()

	var svc models.Service
	if s.cache != nil {
		if err := s.cache.Get(ctx, cacheKey, &svc); err == nil {
			return &svc, nil
		}
	}

	result, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, cacheKey, result, cacheTTL)
	}
	return result, nil
}

func (s *serviceService) GetVersions(ctx context.Context, serviceID uuid.UUID) ([]models.Version, error) {
	return s.repo.GetVersions(serviceID)
}

func (s *serviceService) Create(ctx context.Context, svc *models.Service) error {
	if err := s.repo.Create(svc); err != nil {
		return err
	}
	// No need to invalidate list cache (caching disabled for consistency)
	return nil
}

func (s *serviceService) Update(ctx context.Context, svc *models.Service) error {
	if err := s.repo.Update(svc); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.Delete(ctx, cacheKeyPrefix+svc.ID.String())
	}
	// No need to invalidate list cache (caching disabled for consistency)
	return nil
}

func (s *serviceService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.Delete(ctx, cacheKeyPrefix+id.String())
	}
	// No need to invalidate list cache (caching disabled for consistency)
	return nil
}

func (s *serviceService) CreateVersion(ctx context.Context, version *models.Version) error {
	if err := s.repo.CreateVersion(version); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.Delete(ctx, cacheKeyPrefix+version.ServiceID.String())
	}
	// No need to invalidate list cache (caching disabled for consistency)
	return nil
}
