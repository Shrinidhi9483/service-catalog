package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Service represents an API service in the catalog.
type Service struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Name        string         `gorm:"type:varchar(255);not null;uniqueIndex" json:"name"`
	Description string         `gorm:"type:text;index:idx_service_search" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Versions    []Version      `gorm:"foreignKey:ServiceID;constraint:OnDelete:CASCADE" json:"versions,omitempty"`
}

// Version represents a version of a service.
type Version struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	ServiceID uuid.UUID      `gorm:"type:uuid;not null;index:idx_svc_created" json:"service_id"`
	Version   string         `gorm:"type:varchar(50);not null" json:"version"`
	Changelog string         `gorm:"type:text" json:"changelog"`
	CreatedAt time.Time      `gorm:"index:idx_svc_created" json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate hooks to auto-generate UUIDs.
func (s *Service) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

func (v *Version) BeforeCreate(tx *gorm.DB) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return nil
}

// ServiceFilter holds query parameters for listing services.
type ServiceFilter struct {
	Search   string `query:"search"`
	SortBy   string `query:"sort_by"`
	SortDir  string `query:"sort_dir"`
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
}

// PaginatedResponse wraps a list response with pagination metadata.
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}
