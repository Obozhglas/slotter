package main

import (
	"fmt"
	"strconv"
)

type Slot struct {
	Time   string
	Client string
}

var slots []Slot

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
				add(t)
			case "book":
				var t, client string
				fmt.Scan(&t, &client)
				book(t, client)
			case "cancel":
				var t string
				fmt.Scan(&t)
				cancel(t)
			case "move":
				var from, to string
				fmt.Scan(&from, &to)
				move(from, to)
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

func validTime(t string) bool {
	if minutes(t) == -1 {
		fmt.Println("Неверное время: " + t)
		return false
	}
	return true
}

func find(t string) int {
	for i := range slots {
		if slots[i].Time == t {
			return i
		}
	}
	return -1
}

func add(t string) {
	if !validTime(t) {
		return
	}
	if find(t) != -1 {
		fmt.Println("Слот " + t + " уже есть")
		return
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
	fmt.Println("Слот " + t + " добавлен")
}

func book(t, client string) {
	if !validTime(t) {
		return
	}
	i := find(t)
	if i == -1 {
		fmt.Println("Слота " + t + " нет")
		return
	}
	if slots[i].Client != "" {
		fmt.Println("Слот " + t + " уже занят")
		return
	}
	slots[i].Client = client
	fmt.Println("Записал на " + t + ": " + client)
}

func cancel(t string) {
	if !validTime(t) {
		return
	}
	i := find(t)
	if i == -1 {
		fmt.Println("Слота " + t + " нет")
		return
	}
	if slots[i].Client == "" {
		fmt.Println("На " + t + " никто не записан")
		return
	}
	client := slots[i].Client
	slots[i].Client = ""
	fmt.Println("Отменил запись на " + t + ": " + client)
}

func move(from, to string) {
	if !validTime(from) || !validTime(to) {
		return
	}
	i := find(from)
	if i == -1 {
		fmt.Println("Слота " + from + " нет")
		return
	}
	if slots[i].Client == "" {
		fmt.Println("На " + from + " никто не записан")
		return
	}
	j := find(to)
	if j == -1 {
		fmt.Println("Слота " + to + " нет")
		return
	}
	if slots[j].Client != "" {
		fmt.Println("Слот " + to + " уже занят")
		return
	}
	slots[j].Client = slots[i].Client
	slots[i].Client = ""
	fmt.Println("Перенес на " + to + ": " + slots[j].Client + " (было " + from + ")")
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
