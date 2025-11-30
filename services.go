package interfaces

import "bankapp/internal/domain"

type AccountService interface {
 Deposit(amount float64) error
 Withdraw(amount float64) error
 Transfer(to *domain.Account, amount float64) error
 GetBalance() float64
 GetStatement() string
 GetAccount() *domain.Account
}