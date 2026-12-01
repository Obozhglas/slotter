package schedule

import (
	"errors"
	"strconv"
)

type Slot struct {
	Time   string
	Client string
}

type Schedule struct {
	slots []Slot
}

func New() *Schedule {
	return &Schedule{}
}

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

func (s *Schedule) find(t string) int {
	for i := range s.slots {
		if s.slots[i].Time == t {
			return i
		}
	}
	return -1
}

func (s *Schedule) Add(t string) error {
	if err := checkTime(t); err != nil {
		return err
	}
	if s.find(t) != -1 {
		return &TimeError{Time: t, Err: ErrExists}
	}

	pos := len(s.slots)
	for i := range s.slots {
		if minutes(s.slots[i].Time) > minutes(t) {
			pos = i
			break
		}
	}
	s.slots = append(s.slots, Slot{})
	for j := len(s.slots) - 1; j > pos; j-- {
		s.slots[j] = s.slots[j-1]
	}
	s.slots[pos] = Slot{Time: t}
	return nil
}

func (s *Schedule) Book(t, client string) error {
	if err := checkTime(t); err != nil {
		return err
	}
	i := s.find(t)
	if i == -1 {
		return &TimeError{Time: t, Err: ErrNotFound}
	}
	if s.slots[i].Client != "" {
		return &TimeError{Time: t, Err: ErrTaken}
	}
	s.slots[i].Client = client
	return nil
}

func (s *Schedule) Cancel(t string) (string, error) {
	if err := checkTime(t); err != nil {
		return "", err
	}
	i := s.find(t)
	if i == -1 {
		return "", &TimeError{Time: t, Err: ErrNotFound}
	}
	client := s.slots[i].Client
	if client == "" {
		return "", &TimeError{Time: t, Err: ErrNoClient}
	}
	s.slots[i].Client = ""
	return client, nil
}

func (s *Schedule) Move(from, to string) (string, error) {
	if err := checkTime(from); err != nil {
		return "", err
	}
	if err := checkTime(to); err != nil {
		return "", err
	}
	i := s.find(from)
	if i == -1 {
		return "", &TimeError{Time: from, Err: ErrNotFound}
	}
	if s.slots[i].Client == "" {
		return "", &TimeError{Time: from, Err: ErrNoClient}
	}
	j := s.find(to)
	if j == -1 {
		return "", &TimeError{Time: to, Err: ErrNotFound}
	}
	if s.slots[j].Client != "" {
		return "", &TimeError{Time: to, Err: ErrTaken}
	}
	s.slots[j].Client = s.slots[i].Client
	s.slots[i].Client = ""
	return s.slots[j].Client, nil
}

func (s *Schedule) List() []Slot {
	return s.slots
}

func (s *Schedule) Free() (int, int) {
	count := 0
	for _, sl := range s.slots {
		if sl.Client == "" {
			count++
		}
	}
	return count, len(s.slots)
}
