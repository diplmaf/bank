# Банковское приложение Николаева ИС-323 ✅
---
- package main
<br> oбъявление основного пакета программы

**import (
<br>
"bufio"
"fmt"
"os"
"strconv"
"strings"
"time"
"bankapp/internal/domain"
"bankapp/internal/services"
"bankapp/pkg/storage"
<br>)**
- импорт пакетов: стандартные библиотеки + наши собственные пакеты банковского приложения
---
**func main() {**
- главная функция - точка входа в программу
---
**stor := storage.NewInMemoryStorage()**
- создание хранилища счетов в памяти
---
**scanner := bufio.NewScanner(os.Stdin)**
- создание сканера для чтения ввода пользователя
---
**var currentService services.BankAccountService**
- объявление переменной для текущего банковского сервиса
---
** fmt.Println("Банковское приложение")**
- вывод названия приложения
---
**for {**
- бесконечный цикл главного меню
---
**if currentService == nil {
fmt.Println("\n1. Создать счет")
fmt.Println("2. Выбрать существующий счет")
fmt.Println("3. Показать все счета")
fmt.Println("4. Выйти")
} else {
account := currentService.GetAccount()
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
}**
- условное отображение меню: разное когда счет выбран и не выбран
---
**fmt.Print("Выберите операцию: ")**
- приглашение к вводу
---
**scanner.Scan()**
- чтение ввода пользователя
---
**choice := strings.TrimSpace(scanner.Text())**
- очистка ввода от пробелов
---
**if currentService == nil {**
- блок когда счет не выбран
---
**switch choice {
case "1":
fmt.Print("Введите имя владельца счета: ")
scanner.Scan()
ownerName := strings.TrimSpace(scanner.Text())
if ownerName == "" {
fmt.Println("Ошибка: имя владельца не может быть пустым")
continue
}
account := domain.NewAccount(ownerName)
if err := stor.SaveAccount(account); err != nil {
fmt.Printf("Ошибка при создании счета: %v\n", err)
} else {
currentService = services.NewBankAccountService(account, stor)
fmt.Printf("Счет создан успешно! ID: %s\n", account.ID)
}**
- создание нового счета с проверкой имени
---
**case "2":
fmt.Print("Введите ID счета: ")
scanner.Scan()
accountID := strings.TrimSpace(scanner.Text())
account, err := stor.LoadAccount(accountID)
if err != nil {
fmt.Printf("Ошибка: %v\n", err)
} else {
currentService = services.NewBankAccountService(account, stor)
fmt.Printf("Счет выбран: %s (%s)\n", account.ID, account.OwnerName)
}**
- выбор существующего счета по ID
---
**case "3":
accounts, err := stor.GetAllAccounts()
if err != nil {
fmt.Printf("Ошибка: %v\n", err)
continue
}
if len(accounts) == 0 {
fmt.Println("Нет созданных счетов")
continue
}
fmt.Println("\nСПИСОК ВСЕХ СЧЕТОВ:")
for _, acc := range accounts {
fmt.Printf("ID: %s, Владелец: %s, Баланс: %.2f\n", acc.ID, acc.OwnerName, acc.Balance)
}**
- отображение всех созданных счетов
---
**case "4":
fmt.Println("До свидания!")
return**
- выход из программы
---
**default:
fmt.Println("Неверный выбор")**
- обработка неверного ввода
---
**}**
- конец switch для невыбранного счета
---
**} else {**
- блок когда счет выбран
---
**switch choice {
case "1":
fmt.Print("Введите сумму для пополнения: ")
scanner.Scan()
amount, err := strconv.ParseFloat(scanner.Text(), 64)
if err != nil {
fmt.Println("Ошибка: введите число")
continue
}
if err := currentService.Deposit(amount); err != nil {
fmt.Printf("Ошибка: %v\n", err)
} else {
fmt.Println("Счет пополнен успешно!")
}**
- пополнение счета
---
**case "2":
fmt.Print("Введите сумму для снятия: ")
scanner.Scan()
amount, err := strconv.ParseFloat(scanner.Text(), 64)
if err != nil {
fmt.Println("Ошибка: введите число")
continue
}
if err := currentService.Withdraw(amount); err != nil {
fmt.Printf("Ошибка: %v\n", err)
} else {
fmt.Println("Средства сняты успешно!")
}**
- снятие средств
---
**case "3":
fmt.Print("Введите ID счета получателя: ")
scanner.Scan()
toID := strings.TrimSpace(scanner.Text())
fmt.Print("Введите сумму для перевода: ")
scanner.Scan()
amount, err := strconv.ParseFloat(scanner.Text(), 64)
if err != nil {
fmt.Println("Ошибка: введите число")
continue
}
toAccount, err := stor.LoadAccount(toID)
if err != nil {
fmt.Printf("Ошибка: %v\n", err)
continue
}
if err := currentService.Transfer(toAccount, amount); err != nil {
fmt.Printf("Ошибка: %v\n", err)
} else {
fmt.Println("Перевод выполнен успешно!")
}**
- перевод средств на другой счет
---
**case "4":
balance := currentService.GetBalance()
fmt.Printf("Текущий баланс: %.2f\n", balance)**
- просмотр баланса
---
**case "5":
stmt := currentService.GetStatement()
fmt.Println(stmt)**
- получение выписки по счету
---
**case "6":
currentService = nil
fmt.Println("Текущий счет сброшен")**
- сброс текущего счета
---
**case "7":
fmt.Print("Введите имя владельца счета: ")
scanner.Scan()
ownerName := strings.TrimSpace(scanner.Text())
if ownerName == "" {
fmt.Println("Ошибка: имя не может быть пустым")
continue
}
account := domain.NewAccount(ownerName)
if err := stor.SaveAccount(account); err != nil {
fmt.Printf("Ошибка: %v\n", err)
} else {
currentService = services.NewBankAccountService(account, stor)
fmt.Printf("Новый счет создан! ID: %s\n", account.ID)
}**
- создание нового счета без сброса текущего
---
**case "8":
accounts, err := stor.GetAllAccounts()
if err != nil {
fmt.Printf("Ошибка: %v\n", err)
continue
}
if len(accounts) == 0 {
fmt.Println("Нет созданных счетов")
continue
}
fmt.Println("\nСписок всех счетов:")
for _, acc := range accounts {
fmt.Printf("ID: %s, Владелец: %s, Баланс: %.2f\n", acc.ID, acc.OwnerName, acc.Balance)
}**
- просмотр всех счетов
---
**case "9":
fmt.Println("До свидания!")
return**
- выход из программы
---
**default:
fmt.Println("Неверный выбор")**
- обработка неверного ввода
---
**}**
- конец switch для выбранного счета
---
**}**
- конец условия проверки состояния счета
---
**} **
- конец бесконечного цикла
---
**}**
- конец главной функции
---

# Спасибо за внимание, всех благ

