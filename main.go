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

	return fmt.Errorf("Значение отрицательное или ноль %.2f \n", amount)
}

func (u *user) Withdraw(amount float64) error {

	if amount > 0 {
		if u.balance >= amount {
			u.balance -= amount
			return nil
		}

		return fmt.Errorf("Недостаточно средств, пользователь %s ваш баланс %.2f \n", u.name, u.balance)
	}

	return fmt.Errorf("Значение отрицательное или ноль %.2f \n", amount)
}

func (u *user) PrintBalance() {
	fmt.Printf("Пользователь %s с балансом %.2f \n", u.name, u.balance)
}

func main() {
	user1 := &user{"1", "ivan", 5000}
	user2 := &user{"2", "alex", 1267}
	user3 := &user{"3", "fedor", 3299.99}

	if err := user1.Deposit(365.5); err != nil {
		fmt.Printf("Ошибка депозита: %v \n", err)
	}
	user1.PrintBalance()

	if err := user2.Deposit(175); err != nil {
		fmt.Printf("Ошибка депозита: %v \n", err)
	}
	user2.PrintBalance()

	if err := user3.Deposit(199.99); err != nil {
		fmt.Printf("Ошибка депозита: %v \n", err)
	}
	user3.PrintBalance()

	if err := user1.Withdraw(31); err != nil {
		fmt.Printf("Ошибка вывода: %v \n", err)
	}
	user1.PrintBalance()

	if err := user2.Withdraw(735); err != nil {
		fmt.Printf("Ошибка вывода: %v \n", err)
	}
	user2.PrintBalance()

	if err := user3.Withdraw(82); err != nil {
		fmt.Printf("Ошибка вывода: %v \n", err)
	}
	user3.PrintBalance()

}
