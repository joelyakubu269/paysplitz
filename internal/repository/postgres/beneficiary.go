package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/joelyakubu269/paysplitz/internal/db"
	"github.com/joelyakubu269/paysplitz/internal/models"
	"github.com/joelyakubu269/paysplitz/internal/repository"
)

type BeneficiaryRepository struct {
	queries *db.Queries
}

var _ repository.BeneficiaryRepository = (*BeneficiaryRepository)(nil)

func NewBeneficiaryRepository(queries *db.Queries) *BeneficiaryRepository {
	return &BeneficiaryRepository{
		queries: queries,
	}
}

func (r *BeneficiaryRepository) Create(ctx context.Context, beneficiary *models.Beneficiary) error {
	result, err := r.queries.CreateBeneficiary(ctx, db.CreateBeneficiaryParams{
		UserID:      beneficiary.UserID,
		Name:        beneficiary.Name,
		BankCode:    beneficiary.BankCode,
		BankAccount: beneficiary.BankAccount,
	})
	if err != nil {
		return err
	}

	*beneficiary = *mapBeneficiary(result)
	return nil
}

func (r *BeneficiaryRepository) GetByID(ctx context.Context, id int64) (*models.Beneficiary, error) {
	result, err := r.queries.GetBeneficiaryByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return mapBeneficiary(result), nil
}

func (r *BeneficiaryRepository) GetByUserID(ctx context.Context, userID int64) ([]*models.Beneficiary, error) {
	results, err := r.queries.GetBeneficiariesByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	beneficiaries := make([]*models.Beneficiary, 0, len(results))

	for _, result := range results {
		beneficiaries = append(beneficiaries, mapBeneficiary(result))
	}

	return beneficiaries, nil
}

func (r *BeneficiaryRepository) Update(ctx context.Context, beneficiary *models.Beneficiary) error {
	result, err := r.queries.UpdateBeneficiary(ctx, db.UpdateBeneficiaryParams{
		ID:          beneficiary.ID,
		Name:        beneficiary.Name,
		BankCode:    beneficiary.BankCode,
		BankAccount: beneficiary.BankAccount,
	})
	if err != nil {
		return err
	}

	*beneficiary = *mapBeneficiary(result)
	return nil
}

func (r *BeneficiaryRepository) Deactivate(ctx context.Context, id int64) error {
	return r.queries.DeactivateBeneficiary(ctx, id)
}

func mapBeneficiary(beneficiary db.Beneficiary) *models.Beneficiary {
	return &models.Beneficiary{
		ID:          beneficiary.ID,
		PublicID:    uuid.UUID(beneficiary.PublicID.Bytes),
		UserID:      beneficiary.UserID,
		Name:        beneficiary.Name,
		BankCode:    beneficiary.BankCode,
		BankAccount: beneficiary.BankAccount,
		IsActive:    beneficiary.IsActive,
		CreatedAt:   beneficiary.CreatedAt.Time,
		UpdatedAt:   beneficiary.UpdatedAt.Time,
	}
}
