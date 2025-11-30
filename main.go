package main

import (
 "bufio"
 "fmt"
 "os"
 "strconv"
 "strings"

 "bankapp/internal/domain"
 "bankapp/internal/services"
 "bankapp/pkg/storage"
)

func main() {
 storage := storage.NewInMemoryStorage()
 scanner := bufio.NewScanner(os.Stdin)
 var currentAccountService *services.BankAccountService

 fmt.Println("БАНКОВСКОЕ ПРИЛОЖЕНИЕ ")

 for {
  if currentAccountService == nil {
   showMainMenu()
  } else {
   showAccountMenu(currentAccountService)
  }

  fmt.Print("Выберите операцию: ")
  scanner.Scan()
  choice := strings.TrimSpace(scanner.Text())

  switch choice {
  case "1":
   if currentAccountService == nil {
    createAccount(storage, scanner, &currentAccountService)
   } else {
    depositFunds(currentAccountService, scanner)
   }

  case "2":
   if currentAccountService == nil {
    selectAccount(storage, scanner, &currentAccountService)
   } else {
    withdrawFunds(currentAccountService, scanner)
   }

  case "3":
   if currentAccountService == nil {
    displayAllAccounts(storage)
   } else {
    transferFunds(currentAccountService, storage, scanner)
   }

  case "4":
   if currentAccountService == nil {
    fmt.Println("До свидания!")
    return
   } else {
    showBalance(currentAccountService)
   }

  case "5":
   if currentAccountService != nil {
    showStatement(currentAccountService)
   }

  case "6":
   if currentAccountService != nil {
    currentAccountService = nil
    fmt.Println("Текущий счет сброшен")
   }

  case "7":
   if currentAccountService != nil {
    createAccount(storage, scanner, &currentAccountService)
   }

  case "8":
   if currentAccountService != nil {
    displayAllAccounts(storage)
   }

  case "9":
   if currentAccountService != nil {
    fmt.Println("До свидания!")
    return
   }

  default:
   fmt.Println("Неверный выбор. Попробуйте снова.")
  }
 }
}

func showMainMenu() {
 fmt.Println("\n1. Создать счет")
 fmt.Println("2. Выбрать существующий счет")
 fmt.Println("3. Показать все счета")
 fmt.Println("4. Выйти")
}

func showAccountMenu(service *services.BankAccountService) {
 account := service.GetAccount()
 fmt.Printf("\nТекущий счет: %s (%s)\n", account.ID, account.OwnerName)
 fmt.Println("1. Пополнить счет")
 fmt.Println("2. Снять средства")
 fmt.Println("3. Перевести другому счету")
 fmt.Println("4. Просмотреть баланс")
 fmt.Println("5. Получить выписку")
 fmt.Println("6. Выбрать другой счет")
 fmt.Println("7. Создать новый счет")
 fmt.Println("8. Показать все счета")
 fmt.Println("9. Выйти")
}

func createAccount(storage *storage.InMemoryStorage, scanner *bufio.Scanner, service **services.BankAccountService) {
 fmt.Print("Введите имя владельца счета: ")
 scanner.Scan()
 ownerName := strings.TrimSpace(scanner.Text())

 if ownerName == "" {
  fmt.Printf("Ошибка: %v\n", domain.ErrEmptyOwnerName)
  return
 }

 account := domain.NewAccount(ownerName)
 if err := storage.SaveAccount(account); err != nil {
  fmt.Printf("Ошибка при создании счета: %v\n", err)
 } else {
  *service = services.NewBankAccountService(account, storage)
  fmt.Printf("Счет создан успешно! ID: %s\n", account.ID)
 }
}

func selectAccount(storage *storage.InMemoryStorage, scanner *bufio.Scanner, service **services.BankAccountService) {
 fmt.Print("Введите ID счета: ")
 scanner.Scan()
 accountID := strings.TrimSpace(scanner.Text())

 account, err := storage.LoadAccount(accountID)
 if err != nil {
  fmt.Printf("Ошибка: %v\n", err)
 } else {
  *service = services.NewBankAccountService(account, storage)
  fmt.Printf("Счет выбран: %s (%s)\n", account.ID, account.OwnerName)
 }
}

func depositFunds(service *services.BankAccountService, scanner *bufio.Scanner) {
 fmt.Print("Введите сумму для пополнения: ")
 scanner.Scan()
 amount, err := strconv.ParseFloat(scanner.Text(), 64)
 if err != nil {
  fmt.Println("Ошибка: введите корректное число")
  return
 }

 if err := service.Deposit(amount); err != nil {
  fmt.Printf("Ошибка при пополнении: %v\n", err)
 } else {
  fmt.Printf("Счет пополнен на %.2f успешно!\n", amount)
 }
}
func withdrawFunds(service *services.BankAccountService, scanner *bufio.Scanner) {
 fmt.Print("Введите сумму для снятия: ")
 scanner.Scan()
 amount, err := strconv.ParseFloat(scanner.Text(), 64)
 if err != nil {
  fmt.Println("Ошибка: введите корректное число")
  return
 }

 if err := service.Withdraw(amount); err != nil {
  fmt.Printf("Ошибка при снятии: %v\n", err)
 } else {
  fmt.Printf("Со счета снято %.2f успешно!\n", amount)
 }
}

func transferFunds(service *services.BankAccountService, storage *storage.InMemoryStorage, scanner *bufio.Scanner) {
 fmt.Print("Введите ID счета получателя: ")
 scanner.Scan()
 toAccountID := strings.TrimSpace(scanner.Text())

 fmt.Print("Введите сумму для перевода: ")
 scanner.Scan()
 amount, err := strconv.ParseFloat(scanner.Text(), 64)
 if err != nil {
  fmt.Println("Ошибка: введите корректное число")
  return
 }

 toAccount, err := storage.LoadAccount(toAccountID)
 if err != nil {
  fmt.Printf("Ошибка при поиске счета получателя: %v\n", err)
  return
 }

 if err := service.Transfer(toAccount, amount); err != nil {
  fmt.Printf("Ошибка при переводе: %v\n", err)
 } else {
  fmt.Printf("Перевод на счет %s выполнен успешно!\n", toAccountID)
 }
}

func showBalance(service *services.BankAccountService) {
 balance := service.GetBalance()
 fmt.Printf("Текущий баланс: %.2f\n", balance)
}

func showStatement(service *services.BankAccountService) {
 statement := service.GetStatement()
 fmt.Println(statement)
}

func displayAllAccounts(storage *storage.InMemoryStorage) {
 accounts, err := storage.GetAllAccounts()
 if err != nil {
  fmt.Printf("Ошибка при получении списка счетов: %v\n", err)
  return
 }

 if len(accounts) == 0 {
  fmt.Println("Нет созданных счетов")
  return
 }

 fmt.Println("\nСписок всех счетов:")
 fmt.Println("ID счета | Владелец | Баланс")
 fmt.Println(strings.Repeat("-", 40))
 for _, account := range accounts {
  fmt.Printf("%s | %s | %.2f\n", account.ID, account.OwnerName, account.Balance)
 }
 fmt.Println()
}