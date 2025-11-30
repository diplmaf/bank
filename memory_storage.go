package storage

import "bankapp/internal/domain"

type InMemoryStorage struct {
    accounts map[string]*domain.Account
}

func NewInMemoryStorage() *InMemoryStorage {
    return &InMemoryStorage{
        accounts: make(map[string]*domain.Account),
    }
}

func (s *InMemoryStorage) SaveAccount(account *domain.Account) error {
    s.accounts[account.ID] = account
    return nil
}

func (s *InMemoryStorage) LoadAccount(accountID string) (*domain.Account, error) {
    account, exists := s.accounts[accountID]
    if !exists {
        return nil, domain.ErrAccountNotFound
    }
    return account, nil
}

func (s *InMemoryStorage) GetAllAccounts() ([]*domain.Account, error) {
    accounts := make([]*domain.Account, 0, len(s.accounts))
    for _, account := range s.accounts {
        accounts = append(accounts, account)
    }
    return accounts, nil
}