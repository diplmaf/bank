package interfaces

import "bankapp/internal/domain"

type Storage interface {
 SaveAccount(account *domain.Account) error
 LoadAccount(accountID string) (*domain.Account, error)
 GetAllAccounts() ([]*domain.Account, error)
}