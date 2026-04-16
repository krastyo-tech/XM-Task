package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/xm-company-service/internal/domain"
	"github.com/xm-company-service/internal/kafka"
	"github.com/xm-company-service/internal/repository"
)

type CompanyService struct {
	repo     *repository.PostgresRepository
	producer kafka.Producer
}

func NewCompanyService(repo *repository.PostgresRepository, producer kafka.Producer) *CompanyService {
	return &CompanyService{repo: repo, producer: producer}
}

func (s *CompanyService) Create(ctx context.Context, input *domain.CreateCompanyInput) (*domain.Company, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	company := &domain.Company{
		ID:                uuid.New(),
		Name:              input.Name,
		Description:       input.Description,
		AmountOfEmployees: input.AmountOfEmployees,
		Registered:        input.Registered,
		Type:              input.Type,
	}

	if err := s.repo.Create(ctx, company); err != nil {
		return nil, err
	}

	_ = s.producer.Publish(domain.Event{
		Type:      domain.EventCompanyCreated,
		Timestamp: time.Now().UTC(),
		Data:      company,
	})

	return company, nil
}

func (s *CompanyService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Company, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *CompanyService) Patch(ctx context.Context, id uuid.UUID, input *domain.PatchCompanyInput) (*domain.Company, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	company, err := s.repo.Patch(ctx, id, input)
	if err != nil {
		return nil, err
	}

	_ = s.producer.Publish(domain.Event{
		Type:      domain.EventCompanyUpdated,
		Timestamp: time.Now().UTC(),
		Data:      company,
	})

	return company, nil
}

func (s *CompanyService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	_ = s.producer.Publish(domain.Event{
		Type:      domain.EventCompanyDeleted,
		Timestamp: time.Now().UTC(),
		Data:      map[string]string{"id": id.String()},
	})

	return nil
}
