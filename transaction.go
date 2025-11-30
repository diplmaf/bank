package domain

import "time"

type TransactionType string

const (
 DepositTransaction  TransactionType = "пополнение"
 WithdrawTransaction TransactionType = "снятие"
 TransferTransaction TransactionType = "перевод"
)

type Transaction struct {
 Type      TransactionType
 Amount    float64
 Timestamp time.Time
 Message   string
}