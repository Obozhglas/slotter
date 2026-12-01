package schedule

import (
	"errors"
	"slices"
	"strconv"
	"sync"
)

type Slot struct {
	Time   string `json:"time"`
	Client string `json:"client,omitempty"`
}

type Schedule struct {
	mu    sync.Mutex
	slots []Slot
	store Storage
}

func New(store Storage) (*Schedule, error) {
	slots, err := store.Load()
	if err != nil {
		return nil, err
	}
	return &Schedule{slots: slots, store: store}, nil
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

func (s *Schedule) search(t string) (int, bool) {
	return slices.BinarySearchFunc(s.slots, minutes(t), func(sl Slot, m int) int {
		return minutes(sl.Time) - m
	})
}

func (s *Schedule) Add(t string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkTime(t); err != nil {
		return err
	}
	i, found := s.search(t)
	if found {
		return &TimeError{Time: t, Err: ErrExists}
	}
	s.slots = slices.Insert(s.slots, i, Slot{Time: t})
	return s.store.Save(s.slots)
}

func (s *Schedule) Book(t, client string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkTime(t); err != nil {
		return err
	}
	i, found := s.search(t)
	if !found {
		return &TimeError{Time: t, Err: ErrNotFound}
	}
	if s.slots[i].Client != "" {
		return &TimeError{Time: t, Err: ErrTaken}
	}
	s.slots[i].Client = client
	return s.store.Save(s.slots)
}

func (s *Schedule) Cancel(t string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkTime(t); err != nil {
		return "", err
	}
	i, found := s.search(t)
	if !found {
		return "", &TimeError{Time: t, Err: ErrNotFound}
	}
	client := s.slots[i].Client
	if client == "" {
		return "", &TimeError{Time: t, Err: ErrNoClient}
	}
	s.slots[i].Client = ""
	return client, s.store.Save(s.slots)
}

func (s *Schedule) Move(from, to string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkTime(from); err != nil {
		return "", err
	}
	if err := checkTime(to); err != nil {
		return "", err
	}
	i, found := s.search(from)
	if !found {
		return "", &TimeError{Time: from, Err: ErrNotFound}
	}
	if s.slots[i].Client == "" {
		return "", &TimeError{Time: from, Err: ErrNoClient}
	}
	j, found := s.search(to)
	if !found {
		return "", &TimeError{Time: to, Err: ErrNotFound}
	}
	if s.slots[j].Client != "" {
		return "", &TimeError{Time: to, Err: ErrTaken}
	}
	s.slots[j].Client = s.slots[i].Client
	s.slots[i].Client = ""
	return s.slots[j].Client, s.store.Save(s.slots)
}

func (s *Schedule) List() []Slot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.slots)
}

func (s *Schedule) Free() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, sl := range s.slots {
		if sl.Client == "" {
			count++
		}
	}
	return count, len(s.slots)
}

func (s *Schedule) Next(t string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkTime(t); err != nil {
		return "", err
	}
	i, _ := s.search(t)
	for ; i < len(s.slots); i++ {
		if s.slots[i].Client == "" {
			return s.slots[i].Time, nil
		}
	}
	return "", &TimeError{Time: t, Err: ErrNotFound}
}

func (s *Schedule) Upcoming(now, within int) []Slot {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Slot
	for _, sl := range s.slots {
		left := minutes(sl.Time) - now
		if sl.Client != "" && left > 0 && left <= within {
			out = append(out, sl)
		}
	}
	return out
}
