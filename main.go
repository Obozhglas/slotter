package main

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"slotter/internal/schedule"
)

var messages = map[error]string{
	schedule.ErrBadTime:  "Неверное время: %s",
	schedule.ErrExists:   "Слот %s уже есть",
	schedule.ErrNotFound: "Слота %s нет",
	schedule.ErrNoClient: "На %s никто не записан",
	schedule.ErrTaken:    "Слот %s уже занят",
}

func report(err error) {
	var te *schedule.TimeError
	if errors.As(err, &te) {
		if format, ok := messages[te.Err]; ok {
			fmt.Printf(format+"\n", te.Time)
			return
		}
	}
	fmt.Println("Ошибка:", err)
}

func main() {
	s, err := schedule.New(schedule.FileStorage{Path: "slots.json"})
	if err != nil {
		fmt.Println("Не смог открыть расписание:", err)
		return
	}

	fmt.Println("Как тебя зовут?")
	var name string
	fmt.Scan(&name)
	fmt.Println("Привет, " + name + "! Я Slotter, веду твое расписание")
	fmt.Println("Команды: add, book, cancel, move, list, free, next, exit")
	stop := make(chan struct{})
	go remind(s, stop)

	for {
		var cmd string
		fmt.Scan(&cmd)

		if cmd == "exit" {
			close(stop)
			fmt.Println("До встречи, " + name)
			break
		}

		switch cmd {
		case "add":
			var t string
			fmt.Scan(&t)
			if err := s.Add(t); err != nil {
				report(err)
				continue
			}
			fmt.Println("Слот " + t + " добавлен")
		case "book":
			var t, client string
			fmt.Scan(&t, &client)
			if err := s.Book(t, client); err != nil {
				report(err)
				continue
			}
			fmt.Println("Записал на " + t + ": " + client)
		case "cancel":
			var t string
			fmt.Scan(&t)
			client, err := s.Cancel(t)
			if err != nil {
				report(err)
				continue
			}
			fmt.Println("Отменил запись на " + t + ": " + client)
		case "move":
			var from, to string
			fmt.Scan(&from, &to)
			client, err := s.Move(from, to)
			if err != nil {
				report(err)
				continue
			}
			fmt.Println("Перенес на " + to + ": " + client + " (было " + from + ")")
		case "list":
			slots := s.List()
			if len(slots) == 0 {
				fmt.Println("Слотов пока нет")
			}
			for _, sl := range slots {
				if sl.Client == "" {
					fmt.Println(sl.Time + " свободно")
				} else {
					fmt.Println(sl.Time + " " + sl.Client)
				}
			}
		case "free":
			free, total := s.Free()
			if total == 0 {
				fmt.Println("Слотов пока нет")
				continue
			}
			fmt.Println("Свободно: " + strconv.Itoa(free) + " из " + strconv.Itoa(total))
		case "next":
			var t string
			fmt.Scan(&t)
			slot, err := s.Next(t)
			if errors.Is(err, schedule.ErrNotFound) {
				fmt.Println("После " + t + " свободных слотов нет")
				continue
			}
			if err != nil {
				report(err)
				continue
			}
			fmt.Println("Ближайший свободный: " + slot)
		default:
			fmt.Println("Нет такой команды: " + cmd)
		}
	}
}

func remind(s *schedule.Schedule, stop chan struct{}) {
	sent := map[string]bool{}
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			now := time.Now()
			for _, sl := range s.Upcoming(now.Hour()*60+now.Minute(), 30) {
				key := sl.Time + " " + sl.Client
				if !sent[key] {
					sent[key] = true
					fmt.Println("Напоминание: в " + sl.Time + " придет " + sl.Client)
				}
			}
		}
	}
}
