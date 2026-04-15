package repository_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/shrinidhi/service-catalog/internal/models"
	"github.com/shrinidhi/service-catalog/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.Service{}, &models.Version{}))
	return db
}

func seedServices(t *testing.T, repo repository.ServiceRepository, count int) []models.Service {
	t.Helper()
	var services []models.Service
	for i := 0; i < count; i++ {
		svc := models.Service{
			ID:          uuid.New(),
			Name:        "Service " + string(rune('A'+i)),
			Description: "Description for service " + string(rune('A'+i)),
		}
		require.NoError(t, repo.Create(&svc))
		services = append(services, svc)
	}
	return services
}

func TestServiceRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewServiceRepository(db)

	svc := &models.Service{Name: "Test Service", Description: "A test"}
	err := repo.Create(svc)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, svc.ID)
}

func TestServiceRepository_GetByID(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewServiceRepository(db)

	svc := &models.Service{Name: "Find Me", Description: "Test"}
	require.NoError(t, repo.Create(svc))

	found, err := repo.GetByID(svc.ID)
	require.NoError(t, err)
	assert.Equal(t, svc.ID, found.ID)
	assert.Equal(t, "Find Me", found.Name)
}

func TestServiceRepository_GetByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewServiceRepository(db)

	_, err := repo.GetByID(uuid.New())
	assert.Error(t, err)
}

func TestServiceRepository_List_Pagination(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewServiceRepository(db)
	seedServices(t, repo, 5)

	result, err := repo.List(models.ServiceFilter{Page: 1, PageSize: 2})
	require.NoError(t, err)
	assert.Equal(t, int64(5), result.Total)
	assert.Equal(t, 2, result.PageSize)
	assert.Equal(t, 3, result.TotalPages)

	services := result.Data.([]models.Service)
	assert.Len(t, services, 2)
}

func TestServiceRepository_List_Search(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewServiceRepository(db)

	repo.Create(&models.Service{Name: "Alpha Service", Description: "first"})
	repo.Create(&models.Service{Name: "Beta Service", Description: "second"})
	repo.Create(&models.Service{Name: "Gamma Notifier", Description: "third"})

	result, err := repo.List(models.ServiceFilter{Search: "service", Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(2), result.Total)
}

func TestServiceRepository_List_Sort(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewServiceRepository(db)

	repo.Create(&models.Service{Name: "Zebra"})
	repo.Create(&models.Service{Name: "Alpha"})

	result, err := repo.List(models.ServiceFilter{SortBy: "name", SortDir: "desc", Page: 1, PageSize: 10})
	require.NoError(t, err)
	services := result.Data.([]models.Service)
	assert.Equal(t, "Zebra", services[0].Name)
	assert.Equal(t, "Alpha", services[1].Name)
}

func TestServiceRepository_List_InvalidSort(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewServiceRepository(db)

	repo.Create(&models.Service{Name: "Test"})

	// SQL injection attempt in sort_by is ignored — defaults to "name"
	result, err := repo.List(models.ServiceFilter{SortBy: "name; DROP TABLE services;--", Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
}

func TestServiceRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewServiceRepository(db)

	svc := &models.Service{Name: "Original"}
	require.NoError(t, repo.Create(svc))

	svc.Name = "Updated"
	require.NoError(t, repo.Update(svc))

	found, err := repo.GetByID(svc.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated", found.Name)
}

func TestServiceRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewServiceRepository(db)

	svc := &models.Service{Name: "To Delete"}
	require.NoError(t, repo.Create(svc))
	require.NoError(t, repo.Delete(svc.ID))

	_, err := repo.GetByID(svc.ID)
	assert.Error(t, err)
}

func TestServiceRepository_Versions(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewServiceRepository(db)

	svc := &models.Service{Name: "Versioned"}
	require.NoError(t, repo.Create(svc))

	v1 := &models.Version{ServiceID: svc.ID, Version: "1.0.0", Changelog: "initial"}
	v2 := &models.Version{ServiceID: svc.ID, Version: "2.0.0", Changelog: "update"}
	require.NoError(t, repo.CreateVersion(v1))
	require.NoError(t, repo.CreateVersion(v2))

	versions, err := repo.GetVersions(svc.ID)
	require.NoError(t, err)
	assert.Len(t, versions, 2)
}

func TestServiceRepository_GetByID_WithVersions(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewServiceRepository(db)

	svc := &models.Service{Name: "With Versions"}
	require.NoError(t, repo.Create(svc))

	require.NoError(t, repo.CreateVersion(&models.Version{ServiceID: svc.ID, Version: "1.0.0"}))
	require.NoError(t, repo.CreateVersion(&models.Version{ServiceID: svc.ID, Version: "2.0.0"}))

	found, err := repo.GetByID(svc.ID)
	require.NoError(t, err)
	assert.Len(t, found.Versions, 2)
}
