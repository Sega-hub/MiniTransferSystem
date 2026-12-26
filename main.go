package main

import (
	"fmt"
	"sync"
)

type user struct {
	id      string
	name    string
	balance float64
	mu      sync.Mutex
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

func (u *user) Deposit(amount float64) error {

	u.mu.Lock()
	defer u.mu.Unlock()

	if amount > 0 {
		u.balance += amount
		return nil
	}

	return fmt.Errorf("Значение отрицательное или ноль %.2f \n", amount)

}

func (u *user) Withdraw(amount float64) error {

	u.mu.Lock()
	defer u.mu.Unlock()

	if amount > 0 {
		if u.balance >= amount {
			u.balance -= amount
			return nil
		}

		return fmt.Errorf("Недостаточно средств, ваш баланс %.2f \n", u.balance)
	}

	return fmt.Errorf("Значение отрицательное или ноль %.2f \n", amount)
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

func (ps *paymentSystem) processingTransaction(trc transaction) error {
	sender, ok := ps.users[trc.fromId]
	if !ok {
		return fmt.Errorf("отправитель не найден %s \n", trc.fromId)
	}

	recipient, ok := ps.users[trc.toId]
	if !ok {
		return fmt.Errorf("получатель не найден %s \n", trc.toId)
	}

	errWithdraw := sender.Withdraw(trc.amount)
	if errWithdraw != nil {
		return errWithdraw
	}

	errDeposit := recipient.Deposit(trc.amount)
	if errDeposit != nil {
		return errDeposit
	}

	return nil
}

func (ps *paymentSystem) worker(ch <-chan transaction, wg *sync.WaitGroup) {

	defer wg.Done()

	for t := range ch {
		processError := ps.processingTransaction(t)
		if processError != nil {
			fmt.Printf("worker ошибка %v", processError.Error())
		}
	}

}

func main() {

	//v1
	user1 := &user{"1", "ivan", 5000, sync.Mutex{}}
	user2 := &user{"2", "alex", 1267, sync.Mutex{}}
	user3 := &user{"3", "fedor", 3299.99, sync.Mutex{}}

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

	usersSlice := []*user{user1, user2, user3}

	for _, user := range usersSlice {
		fmt.Printf("Пользователь: %s баланс %.2f \n", user.name, user.balance)
	}

	// v2

	trc1 := transaction{"1", "3", 5400}
	trc2 := transaction{"1", "2", 250}
	trc3 := transaction{"2", "1", 1600}
	trc4 := transaction{"1", "2", 1600}

	ps := &paymentSystem{}

	ps.addUser(user1)
	ps.addUser(user2)
	ps.addUser(user3)

	ps.addTransaction(trc1)
	ps.addTransaction(trc2)
	ps.addTransaction(trc3)
	ps.addTransaction(trc4)

	//v3

	var wg sync.WaitGroup
	ch := make(chan transaction, len(ps.transactionQueue))

	//создаём 3 воркера
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go ps.worker(ch, &wg)
	}

	//передача транзакций, ведь у нас канал пустой
	for _, t := range ps.transactionQueue {
		ch <- t
	}

	close(ch)
	wg.Wait()

	usersSlice = []*user{user1, user2, user3}

	for _, user := range usersSlice {
		fmt.Printf("Пользователь: %s баланс %.2f \n", user.name, user.balance)
	}

}
