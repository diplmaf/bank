package services

import (
 "fmt"
 "strings"
 "time"

 "bankapp/internal/domain"
 "bankapp/internal/interfaces"
)

type BankAccountService struct {
 account *domain.Account
 storage interfaces.Storage
}

func NewBankAccountService(account *domain.Account, storage interfaces.Storage) *BankAccountService {
 return &BankAccountService{
  account: account,
  storage: storage,
 }
}

func (s *BankAccountService) Deposit(amount float64) error {
 if amount <= 0 {
  return domain.ErrInvalidAmount
 }

 s.account.Balance += amount
 s.account.Transactions = append(s.account.Transactions, domain.Transaction{
  Type:      domain.DepositTransaction,
  Amount:    amount,
  Timestamp: time.Now(),
  Message:   fmt.Sprintf("Пополнение счета на %.2f", amount),
 })

 return s.storage.SaveAccount(s.account)
}

func (s *BankAccountService) Withdraw(amount float64) error {
 if amount <= 0 {
  return domain.ErrInvalidAmount
 }

 if s.account.Balance < amount {
  return domain.ErrInsufficientFunds
 }

 s.account.Balance -= amount
 s.account.Transactions = append(s.account.Transactions, domain.Transaction{
  Type:      domain.WithdrawTransaction,
  Amount:    amount,
  Timestamp: time.Now(),
  Message:   fmt.Sprintf("Снятие со счета %.2f", amount),
 })

 return s.storage.SaveAccount(s.account)
}

func (s *BankAccountService) Transfer(to *domain.Account, amount float64) error {
 if amount <= 0 {
  return domain.ErrInvalidAmount
 }

 if s.account.Balance < amount {
  return domain.ErrInsufficientFunds
 }

 if s.account.ID == to.ID {
  return domain.ErrSameAccountTransfer
 }

 s.account.Balance -= amount
 to.Balance += amount

 s.account.Transactions = append(s.account.Transactions, domain.Transaction{
  Type:      domain.TransferTransaction,
  Amount:    amount,
  Timestamp: time.Now(),
  Message:   fmt.Sprintf("Перевод на счет %s: %.2f", to.ID, amount),
 })

 to.Transactions = append(to.Transactions, domain.Transaction{
  Type:      domain.TransferTransaction,
  Amount:    amount,
  Timestamp: time.Now(),
  Message:   fmt.Sprintf("Перевод от счета %s: %.2f", s.account.ID, amount),
 })

 if err := s.storage.SaveAccount(s.account); err != nil {
  return err
 }
 return s.storage.SaveAccount(to)
}

func (s *BankAccountService) GetBalance() float64 {
 return s.account.Balance
}

func (s *BankAccountService) GetStatement() string {
 if len(s.account.Transactions) == 0 {
  return "История транзакций пуста"
 }

 var sb strings.Builder
 sb.WriteString("Выписка по счету:\n")
 sb.WriteString(fmt.Sprintf("Счет: %s, Владелец: %s\n", s.account.ID, s.account.OwnerName))
 sb.WriteString("Дата и время | Тип операции | Сумма | Описание\n")
 sb.WriteString(strings.Repeat("-", 70) + "\n")

 for _, tx := range s.account.Transactions {
  sb.WriteString(fmt.Sprintf("%s | %s | %.2f | %s\n",
   tx.Timestamp.Format("02.01.2006 15:04:05"),
   tx.Type,
   tx.Amount,
   tx.Message,
  ))
 }

 sb.WriteString(fmt.Sprintf("\nТекущий баланс: %.2f\n", s.account.Balance))
 return sb.String()
}

func (s *BankAccountService) GetAccount() *domain.Account {
 return s.account
}