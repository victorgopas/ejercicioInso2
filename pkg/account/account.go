// Package account provides a deliberately SHALLOW bank account module.
//
// This is the starting point for the coding dojo. Every field is exposed
// through getters and setters, and all business logic lives in free functions
// outside the struct. The caller must interrogate the account, make every
// decision, and mutate its state directly.
//
// Your job: refactor this through three rounds into a DEEP module.
package account

import (
	"errors"
	"fmt"
	"time"
)

// Account is a shallow data holder — all fields are accessed through
// getters and setters, and all logic lives outside the struct.
type Account struct {
	owner          string
	balance        float64
	overdraftLimit float64
	frozen         bool
	transactions   []Transaction // ← Nuevo campo interno
}
type Transaction struct {
	Timestamp   time.Time
	Type        string // "withdrawal", "deposit", "transfer_in", "transfer_out"
	Amount      float64
	Balance     float64
	Description string
}

func (a *Account) Transactions() []Transaction {
	// Retornamos una copia para evitar que el caller mute nuestro slice interno
	result := make([]Transaction, len(a.transactions))
	copy(result, a.transactions)
	return result
}

// New creates a new account with the given owner and overdraft limit.
func New(owner string, overdraftLimit float64) *Account {
	return &Account{
		owner:          owner,
		overdraftLimit: overdraftLimit,
	}
}

func (a *Account) GetOwner() string {
	return a.owner
}

func (a *Account) GetBalance() float64 {
	return a.balance
}

func (a *Account) GetOverdraftLimit() float64 {
	return a.overdraftLimit
}

// func (a *Account) GetIsFrozen() bool {
// 	return a.frozen
// }

func (a *Account) SetOwner(owner string) {
	a.owner = owner
}

func (a *Account) Balance() float64 {
	amount := a.balance
	if a.frozen {
		amount = 0
	}
	return amount
}

// func (a *Account) SetBalance(balance float64) {
// 	a.balance = balance
// }

func (a *Account) SetOverdraftLimit(limit float64) {
	a.overdraftLimit = limit
}

//	func (a *Account) SetIsFrozen(frozen bool) {
//		a.frozen = frozen
//	}
func (a *Account) Withdraw(amount float64) error {
	if a.frozen {
		return errors.New("account is frozen")
	}
	if amount <= 0 {
		return fmt.Errorf("invalid amount: %.2f", amount)
	}
	if a.balance-amount < -a.overdraftLimit {
		return errors.New("insufficient funds")
	}

	a.balance -= amount
	a.transactions = append(a.transactions, Transaction{
		Timestamp:   time.Now(),
		Type:        "withdrawal",
		Amount:      amount,
		Balance:     a.balance,
		Description: fmt.Sprintf("Withdrawal of %.2f", amount),
	})
	return nil
}

func (a *Account) Deposit(amount float64) error {
	if a.frozen {
		return errors.New("account is frozen")
	}
	if amount <= 0 {
		return fmt.Errorf("invalid amount: %.2f", amount)
	}

	a.balance += amount
	a.transactions = append(a.transactions, Transaction{
		Timestamp:   time.Now(),
		Type:        "deposit",
		Amount:      amount,
		Balance:     a.balance,
		Description: fmt.Sprintf("Deposit of %.2f", amount),
	})
	return nil
}

func (a *Account) Transfer(to *Account, amount float64) error {
	if a.frozen {
		return errors.New("source account is frozen")
	}
	if to.frozen {
		return errors.New("destination account is frozen")
	}
	if amount <= 0 {
		return fmt.Errorf("invalid amount: %.2f", amount)
	}
	if a.balance-amount < -a.overdraftLimit {
		return errors.New("insufficient funds")
	}

	a.balance -= amount
	to.balance += amount

	// Registrar en cuenta origen
	a.transactions = append(a.transactions, Transaction{
		Timestamp:   time.Now(),
		Type:        "transfer_out",
		Amount:      amount,
		Balance:     a.balance,
		Description: fmt.Sprintf("Transfer out to %s of %.2f", to.owner, amount),
	})

	// Registrar en cuenta destino
	to.transactions = append(to.transactions, Transaction{
		Timestamp:   time.Now(),
		Type:        "transfer_in",
		Amount:      amount,
		Balance:     to.balance,
		Description: fmt.Sprintf("Transfer in from %s of %.2f", a.owner, amount),
	})

	return nil
}

func (a *Account) Freeze() error {
	if a.frozen {
		return errors.New("account is already frozen")
	}
	a.frozen = true
	return nil
}

func (a *Account) Unfreeze() error {
	if !a.frozen {
		return errors.New("account is not frozen")
	}
	a.frozen = false
	return nil
}

// // Withdraw removes money from the account.
// // The caller must deal with: frozen checks, amount validation, overdraft logic.
// func Withdraw(account *Account, amount float64) error {
// 	if account.GetIsFrozen() {
// 		return errors.New("account is frozen")
// 	}
// 	if amount <= 0 {
// 		return fmt.Errorf("invalid amount: %.2f", amount)
// 	}
// 	if account.GetBalance()-amount < -account.GetOverdraftLimit() {
// 		return errors.New("insufficient funds")
// 	}
// 	account.SetBalance(account.GetBalance() - amount)
// 	return nil
// }

// Deposit adds money to the account.
// The caller must deal with: frozen checks, amount validation.
// func Deposit(account *Account, amount float64) error {
// 	if account.GetIsFrozen() {
// 		return errors.New("account is frozen")
// 	}
// 	if amount <= 0 {
// 		return fmt.Errorf("invalid amount: %.2f", amount)
// 	}
// 	account.SetBalance(account.GetBalance() + amount)
// 	return nil
// }

// Transfer moves money from one account to another.
// The caller must deal with: frozen checks on both accounts, amount validation,
// overdraft logic — reaching into the internals of two objects.
// func Transfer(from, to *Account, amount float64) error {
// 	if from.GetIsFrozen() {
// 		return errors.New("source account is frozen")
// 	}
// 	if to.GetIsFrozen() {
// 		return errors.New("destination account is frozen")
// 	}
// 	if amount <= 0 {
// 		return fmt.Errorf("invalid amount: %.2f", amount)
// 	}
// 	if from.GetBalance()-amount < -from.GetOverdraftLimit() {
// 		return errors.New("insufficient funds")
// 	}
// 	from.SetBalance(from.GetBalance() - amount)
// 	to.SetBalance(to.GetBalance() + amount)
// 	return nil
// }

// Freeze prevents any further operations on the account.
// func Freeze(account *Account) error {
// 	if account.GetIsFrozen() {
// 		return errors.New("account is already frozen")
// 	}
// 	account.SetIsFrozen(true)
// 	return nil
// }

// // Unfreeze re-enables operations on the account.
// func Unfreeze(account *Account) error {
// 	if !account.GetIsFrozen() {
// 		return errors.New("account is not frozen")
// 	}
// 	account.SetIsFrozen(false)
// 	return nil
// }
