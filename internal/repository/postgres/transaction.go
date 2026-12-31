package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/joelyakubu269/paysplitz/internal/db"
	"github.com/joelyakubu269/paysplitz/internal/models"
	"github.com/joelyakubu269/paysplitz/internal/repository"
)

type TransactionRepository struct {
	queries *db.Queries
}

var _ repository.TransactionRepository = (*TransactionRepository)(nil)

func NewTransactionRepository(queries *db.Queries) *TransactionRepository {
	return &TransactionRepository{
		queries: queries,
	}
}

func (r *TransactionRepository) Create(ctx context.Context, transaction *models.Transaction) error {
	result, err := r.queries.CreateTransaction(ctx, db.CreateTransactionParams{
		UserID:         transaction.UserID,
		ProviderRef:    transaction.ProviderRef,
		AmountReceived: transaction.AmountReceived,
	})
	if err != nil {
		return err
	}

	*transaction = *mapTransaction(result)
	return nil
}

func (r *TransactionRepository) GetByID(ctx context.Context, id int64) (*models.Transaction, error) {
	result, err := r.queries.GetTransactionByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return mapTransaction(result), nil
}

func (r *TransactionRepository) GetByUserID(ctx context.Context, userID int64) ([]*models.Transaction, error) {
	results, err := r.queries.GetTransactionsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	transactions := make([]*models.Transaction, 0, len(results))

	for _, result := range results {
		transactions = append(transactions, mapTransaction(result))
	}

	return transactions, nil
}

func mapTransaction(transaction db.Transaction) *models.Transaction {
	return &models.Transaction{
		ID:             transaction.ID,
		PublicID:       uuid.UUID(transaction.PublicID.Bytes),
		UserID:         transaction.UserID,
		ProviderRef:    transaction.ProviderRef,
		AmountReceived: transaction.AmountReceived,
		Status:         transaction.Status,
		CreatedAt:      transaction.CreatedAt.Time,
		UpdatedAt:      transaction.UpdatedAt.Time,
	}
}
