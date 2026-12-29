package main

import "fmt"

type user struct {
	id      string
	name    string
	balance float64
}

func (u *user) Deposit(amount float64) error {

	if amount > 0 {
		u.balance += amount
		return nil
	}

	return fmt.Errorf("a negative or zero value")
}

func (u *user) Withdraw(amount float64) error {

	if amount > 0 {
		if u.balance >= amount {
			u.balance -= amount
			return nil
		}

		return fmt.Errorf("insufficient funds")
	}

	return fmt.Errorf("a negative or zero value")
}

func (u *user) PrintBalance() {
	fmt.Printf("Пользователь %s с балансом %.2f \n", u.name, u.balance)
}

func main() {
	user1 := &user{"1", "ivan", 5000}
	user2 := &user{"2", "alex", 1267}
	user3 := &user{"3", "fedor", 3299.99}

	if err := user1.Deposit(-50); err != nil {
		fmt.Printf("Deposit error: %v \n", err)
	}
	user1.PrintBalance()

	if err := user2.Deposit(175); err != nil {
		fmt.Printf("Deposit error: %v \n", err)
	}
	user2.PrintBalance()

	if err := user3.Deposit(199.99); err != nil {
		fmt.Printf("Deposit error: %v \n", err)
	}
	user3.PrintBalance()

	if err := user1.Withdraw(31); err != nil {
		fmt.Printf("Withdraw error: %v \n", err)
	}
	user1.PrintBalance()

	if err := user2.Withdraw(735); err != nil {
		fmt.Printf("Withdraw error: %v \n", err)
	}
	user2.PrintBalance()

	if err := user3.Withdraw(82); err != nil {
		fmt.Printf("Withdraw error: %v \n", err)
	}
	user3.PrintBalance()

}
