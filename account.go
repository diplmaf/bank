package domain

import (
"fmt"
"time"
)

type Account struct {
 ID           string
 OwnerName    string
 Balance      float64
 CreatedAt    time.Time
 Transactions []Transaction
}

func NewAccount(ownerName string) *Account {
 return &Account{
  ID:           generateAccountID(),
  OwnerName:    ownerName,
  Balance:      0,
  CreatedAt:    time.Now(),
  Transactions: []Transaction{},
 }
}

func generateAccountID() string {
 return fmt.Sprintf("ACC%d", time.Now().UnixNano())
}