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

func (u *user) Withdrawl(amount float64) error {

	if amount > 0 {
		if u.balance >= amount {
			u.balance -= amount
			return nil
		}

		return fmt.Errorf("Недостаточно средств, ваш баланс %.2f \n", u.balance)
	}

	return fmt.Errorf("Значение отрицательное или ноль %.2f \n", amount)
}

func main() {
	user1 := &user{"1", "ivan", 0}
	user2 := &user{"2", "alex", 0}
	user3 := &user{"3", "fedor", 0}

	if err := user1.Deposit(365.5); err != nil {
		fmt.Printf("Ошибка депозита: %v \n", err)
	}
	if err := user2.Deposit(175); err != nil {
		fmt.Printf("Ошибка депозита: %v \n", err)
	}
	if err := user3.Deposit(199.99); err != nil {
		fmt.Printf("Ошибка депозита: %v \n", err)
	}

	if err := user1.Withdrawl(31); err != nil {
		fmt.Printf("Ошибка вывода: %v \n", err)
	}

	if err := user2.Withdrawl(735); err != nil {
		fmt.Printf("Ошибка вывода: %v \n", err)
	}

	if err := user3.Withdrawl(82); err != nil {
		fmt.Printf("Ошибка вывода: %v \n", err)
	}

	usersSlice := []user{*user1, *user2, *user3}

	for _, user := range usersSlice {
		fmt.Printf("Пользователь: %s баланс %.2f \n", user.name, user.balance)
	}

}
