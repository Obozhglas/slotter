package main

import (
	"fmt"
	"strconv"
	"errors"
)

type Slot struct {
	Time   string
	Client string
}

var slots []Slot

var (
	ErrBadTime  = errors.New("неверное время")
	ErrExists   = errors.New("слот уже есть")
	ErrNotFound = errors.New("слота нет")
	ErrNoClient = errors.New("никто не записан")
	ErrTaken    = errors.New("слот уже занят")
)

type TimeError struct {
	Time string
	Err  error
}

func (e *TimeError) Error() string {
	return e.Err.Error() + ": " + e.Time
}

func (e *TimeError) Unwrap() error {
	return e.Err
}

var messages = map[error]string{
	ErrBadTime:  "Неверное время: %s",
	ErrExists:   "Слот %s уже есть",
	ErrNotFound: "Слота %s нет",
	ErrNoClient: "На %s никто не записан",
	ErrTaken:    "Слот %s уже занят",
}

func report(err error) {
	var te *TimeError
	if errors.As(err, &te) {
		if format, ok := messages[te.Err]; ok {
			fmt.Printf(format+"\n", te.Time)
			return
		}
	}
	fmt.Println("Ошибка:", err)
}

func main() {
	fmt.Println("Как тебя зовут?")
	var name string
	fmt.Scan(&name)
	fmt.Println("Привет, " + name + "! Я Slotter, веду твое расписание")
	fmt.Println("Команды: add, book, cancel, move, list, free, exit")

	for {
		var cmd string
		fmt.Scan(&cmd)

		if cmd == "exit" {
			fmt.Println("До встречи, " + name)
			break
		}

		switch cmd {
			case "add":
				var t string
				fmt.Scan(&t)
				if err := add(t); err != nil {
					report(err)
					continue
				}
				fmt.Println("Слот " + t + " добавлен")
			case "book":
				var t, client string
				fmt.Scan(&t, &client)
				if err := book(t, client); err != nil {
					report(err)
					continue
				}
				fmt.Println("Записал на " + t + ": " + client)
			case "cancel":
				var t string
				fmt.Scan(&t)
				client, err := cancel(t)
				if err != nil {
					report(err)
					continue
				}
				fmt.Println("Отменил запись на " + t + ": " + client)
			case "move":
				var from, to string
				fmt.Scan(&from, &to)
				client, err := move(from, to)
				if err != nil {
					report(err)
					continue
				}
				fmt.Println("Перенес на " + to + ": " + client + " (было " + from + ")")
			case "list":
				list()
			case "free":
				free()
			default:
				fmt.Println("Нет такой команды: " + cmd)
		}
	}
}

func minutes(t string) int {
	if len(t) != 5 || t[2] != ':' {
		return -1
	}
	for i, c := range t {
		if i != 2 && (c < '0' || c > '9') {
			return -1
		}
	}
	h, err := strconv.Atoi(t[:2])
	if err != nil {
		return -1
	}
	m, err := strconv.Atoi(t[3:])
	if err != nil {
		return -1
	}
	if h > 23 || m > 59 {
		return -1
	}
	return h*60 + m
}

func checkTime(t string) error {
	if minutes(t) == -1 {
		return &TimeError{Time: t, Err: ErrBadTime}
	}
	return nil
}

func find(t string) int {
	for i := range slots {
		if slots[i].Time == t {
			return i
		}
	}
	return -1
}

func add(t string) error {
	if err := checkTime(t); err != nil {
		return err
	}
	if find(t) != -1 {
		return &TimeError{Time: t, Err: ErrExists}
	}

	pos := len(slots)
	for i := range slots {
		if minutes(slots[i].Time) > minutes(t) {
			pos = i
			break
		}
	}
	slots = append(slots, Slot{})
	for j := len(slots) - 1; j > pos; j-- {
		slots[j] = slots[j-1]
	}
	slots[pos] = Slot{Time: t}
	return nil
}

func book(t, client string) error {
	if err := checkTime(t); err != nil {
		return err
	}
	i := find(t)
	if i == -1 {
		return &TimeError{Time: t, Err: ErrNotFound}
	}
	if slots[i].Client != "" {
		return &TimeError{Time: t, Err: ErrTaken}
	}
	slots[i].Client = client
	return nil
}

func cancel(t string) (string, error) {
	if err := checkTime(t); err != nil {
		return "", err
	}
	i := find(t)
	if i == -1 {
		return "", &TimeError{Time: t, Err: ErrNotFound}
	}
	client := slots[i].Client
	if client == "" {
		return "", &TimeError{Time: t, Err: ErrNoClient}
	}
	slots[i].Client = ""
	return client, nil
}

func move(from, to string) (string, error) {
	if err := checkTime(from); err != nil {
		return "", err
	}
	if err := checkTime(to); err != nil {
		return "", err
	}
	i := find(from)
	if i == -1 {
		return "", &TimeError{Time: from, Err: ErrNotFound}
	}
	if slots[i].Client == "" {
		return "", &TimeError{Time: from, Err: ErrNoClient}
	}
	j := find(to)
	if j == -1 {
		return "", &TimeError{Time: to, Err: ErrNotFound}
	}
	if slots[j].Client != "" {
		return "", &TimeError{Time: to, Err: ErrTaken}
	}
	slots[j].Client = slots[i].Client
	slots[i].Client = ""
	return slots[j].Client, nil
}

func list() {
	if len(slots) == 0 {
		fmt.Println("Слотов пока нет")
		return
	}
	for _, s := range slots {
		if s.Client == "" {
			fmt.Println(s.Time + " свободно")
		} else {
			fmt.Println(s.Time + " " + s.Client)
		}
	}
}

func free() {
	if len(slots) == 0 {
		fmt.Println("Слотов пока нет")
		return
	}
	count := 0
	for _, s := range slots {
		if s.Client == "" {
			count++
		}
	}
	fmt.Println("Свободно: " + strconv.Itoa(count) + " из " + strconv.Itoa(len(slots)))
}
