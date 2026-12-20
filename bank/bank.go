package bank

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func NewBankAccount(accountNumber, holderName string) *BankAccount {
	return &BankAccount{
		AccountNumber: accountNumber,
		HolderName:    holderName,
	}
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Deposit: +%.2f (Balance: %.2f)", amount, b.Balance))
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdrawal amount must be greater than 0")
	}
	if amount > b.Balance {
		return errors.New("insufficient funds")
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Withdraw: -%.2f (Balance: %.2f)", amount, b.Balance))
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func (b *BankAccount) RunMenu(scanner *bufio.Scanner) {
	for {
		fmt.Printf("\nBank Account (%s - %s)\n", b.AccountNumber, b.HolderName)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			fmt.Print("Amount: ")
			scanner.Scan()
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := b.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}
		case "2":
			fmt.Print("Amount: ")
			scanner.Scan()
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := b.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", b.GetBalance())
		case "4":
			if len(b.Transactions) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			for i, tx := range b.Transactions {
				fmt.Printf("%d. %s\n", i+1, tx)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
