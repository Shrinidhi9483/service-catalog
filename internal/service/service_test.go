package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/shrinidhi/service-catalog/internal/models"
	"github.com/shrinidhi/service-catalog/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// --- Mock Repository ---

type MockServiceRepository struct {
	mock.Mock
}

func (m *MockServiceRepository) List(filter models.ServiceFilter) (*models.PaginatedResponse, error) {
	args := m.Called(filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PaginatedResponse), args.Error(1)
}

func (m *MockServiceRepository) GetByID(id uuid.UUID) (*models.Service, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Service), args.Error(1)
}

func (m *MockServiceRepository) GetVersions(serviceID uuid.UUID) ([]models.Version, error) {
	args := m.Called(serviceID)
	return args.Get(0).([]models.Version), args.Error(1)
}

func (m *MockServiceRepository) Create(svc *models.Service) error {
	args := m.Called(svc)
	return args.Error(0)
}

func (m *MockServiceRepository) Update(svc *models.Service) error {
	args := m.Called(svc)
	return args.Error(0)
}

func (m *MockServiceRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockServiceRepository) CreateVersion(v *models.Version) error {
	args := m.Called(v)
	return args.Error(0)
}

// --- Tests ---

func TestServiceService_List(t *testing.T) {
	mockRepo := new(MockServiceRepository)
	svc := service.NewServiceService(mockRepo, nil)
	ctx := context.Background()

	expected := &models.PaginatedResponse{
		Data:       []models.Service{{Name: "Test"}},
		Total:      1,
		Page:       1,
		PageSize:   12,
		TotalPages: 1,
	}

	filter := models.ServiceFilter{Page: 1, PageSize: 12}
	mockRepo.On("List", filter).Return(expected, nil)

	result, err := svc.List(ctx, filter)
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
	mockRepo.AssertExpectations(t)
}

func TestServiceService_GetByID(t *testing.T) {
	mockRepo := new(MockServiceRepository)
	svc := service.NewServiceService(mockRepo, nil)
	ctx := context.Background()

	id := uuid.New()
	expected := &models.Service{ID: id, Name: "Found"}
	mockRepo.On("GetByID", id).Return(expected, nil)

	result, err := svc.GetByID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "Found", result.Name)
	mockRepo.AssertExpectations(t)
}

func TestServiceService_Create(t *testing.T) {
	mockRepo := new(MockServiceRepository)
	svc := service.NewServiceService(mockRepo, nil)
	ctx := context.Background()

	newSvc := &models.Service{Name: "New Service"}
	mockRepo.On("Create", newSvc).Return(nil)

	err := svc.Create(ctx, newSvc)
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestServiceService_Update(t *testing.T) {
	mockRepo := new(MockServiceRepository)
	svc := service.NewServiceService(mockRepo, nil)
	ctx := context.Background()

	existing := &models.Service{ID: uuid.New(), Name: "Updated"}
	mockRepo.On("Update", existing).Return(nil)

	err := svc.Update(ctx, existing)
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestServiceService_Delete(t *testing.T) {
	mockRepo := new(MockServiceRepository)
	svc := service.NewServiceService(mockRepo, nil)
	ctx := context.Background()

	id := uuid.New()
	mockRepo.On("Delete", id).Return(nil)

	err := svc.Delete(ctx, id)
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestServiceService_GetVersions(t *testing.T) {
	mockRepo := new(MockServiceRepository)
	svc := service.NewServiceService(mockRepo, nil)
	ctx := context.Background()

	id := uuid.New()
	versions := []models.Version{
		{Version: "1.0.0"},
		{Version: "2.0.0"},
	}
	mockRepo.On("GetVersions", id).Return(versions, nil)

	result, err := svc.GetVersions(ctx, id)
	require.NoError(t, err)
	assert.Len(t, result, 2)
	mockRepo.AssertExpectations(t)
}

func TestServiceService_CreateVersion(t *testing.T) {
	mockRepo := new(MockServiceRepository)
	svc := service.NewServiceService(mockRepo, nil)
	ctx := context.Background()

	ver := &models.Version{ServiceID: uuid.New(), Version: "3.0.0"}
	mockRepo.On("CreateVersion", ver).Return(nil)

	err := svc.CreateVersion(ctx, ver)
	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
