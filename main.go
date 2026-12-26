package main

import "fmt"

type user struct {
	id      string
	name    string
	balance float64
}

type transaction struct {
	fromId string
	toId   string
	amount float64
}

type paymentSystem struct {
	users            map[string]*user
	transactionQueue []transaction
}

func (ps *paymentSystem) addUser(u *user) {

	if ps.users == nil {
		ps.users = make(map[string]*user)
	}

	ps.users[u.id] = u

}

func (ps *paymentSystem) addTransaction(trc transaction) {

	ps.transactionQueue = append(ps.transactionQueue, trc)

}

func (ps *paymentSystem) processingTransaction(trc transaction) {
	sender, ok := ps.users[trc.fromId]
	if !ok {
		fmt.Println("processingTransaction пользователь с таким ID не найден (sender)")
		return
	}

	recipient, ok := ps.users[trc.toId]
	if !ok {
		fmt.Println("processingTransaction пользователь с таким ID не найден (recipient)")
		return
	}

	errWithdraw := sender.Withdraw(trc.amount)
	if errWithdraw != nil {
		fmt.Printf("Ошибка %v", errWithdraw)
		return
	}

	errDeposit := recipient.Deposit(trc.amount)
	if errDeposit != nil {
		fmt.Printf("Ошибка %v", errDeposit)
		return
	}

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

		return fmt.Errorf("Недостаточно средств, ваш баланс %.2f \n", u.balance)
	}

	return fmt.Errorf("Значение отрицательное или ноль %.2f \n", amount)
}

func main() {

	//v1

	user1 := &user{"1", "ivan", 5000}
	user2 := &user{"2", "alex", 1267}
	user3 := &user{"3", "fedor", 3299.99}

	if err := user1.Deposit(365.5); err != nil {
		fmt.Printf("Ошибка депозита: %v \n", err)
	}
	if err := user2.Deposit(175); err != nil {
		fmt.Printf("Ошибка депозита: %v \n", err)
	}
	if err := user3.Deposit(199.99); err != nil {
		fmt.Printf("Ошибка депозита: %v \n", err)
	}

	if err := user1.Withdraw(31); err != nil {
		fmt.Printf("Ошибка вывода: %v \n", err)
	}

	if err := user2.Withdraw(735); err != nil {
		fmt.Printf("Ошибка вывода: %v \n", err)
	}

	if err := user3.Withdraw(82); err != nil {
		fmt.Printf("Ошибка вывода: %v \n", err)
	}

	usersSlice := []user{*user1, *user2, *user3}

	for _, user := range usersSlice {
		fmt.Printf("Пользователь: %s баланс %.2f \n", user.name, user.balance)
	}

	// v2

	trc1 := transaction{"1", "3", 5400}
	trc2 := transaction{"1", "2", 250}
	trc3 := transaction{"2", "4", 1600}

	ps := &paymentSystem{}

	ps.addUser(user1)
	ps.addUser(user2)
	ps.addUser(user3)

	ps.addTransaction(trc1)
	ps.addTransaction(trc2)
	ps.addTransaction(trc3)

	for _, val := range ps.transactionQueue {
		ps.processingTransaction(val)
	}
}
