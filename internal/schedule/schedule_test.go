package schedule

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name string
		time string
		want error
	}{
		{"новый слот", "10:00", nil},
		{"тот же слот", "10:00", ErrExists},
		{"неверный час", "25:00", ErrBadTime},
		{"без двоеточия", "1000", ErrBadTime},
	}
	s, _ := New(&MemoryStorage{})
	for _, tt := range tests {
		err := s.Add(tt.time)
		if !errors.Is(err, tt.want) {
			t.Errorf("%s: Add(%q) = %v, ждали %v", tt.name, tt.time, err, tt.want)
		}
	}
}

func TestAddKeepOrders(t *testing.T) {
	s, _ := New(&MemoryStorage{})
	for _, tm := range []string{"12:00", "09:30", "10:15"} {
		s.Add(tm)
	}
	got := s.List()
	want := []string{"09:30", "10:15", "12:00"}
	for i := range want {
		if got[i].Time != want[i] {
			t.Fatalf("слот %d = %s, ждали %s", i, got[i].Time, want[i])
		}
	}
}

func TestMove(t *testing.T) {
	s, _ := New(&MemoryStorage{})
	s.Add("10:00")
	s.Add("11:00")
	s.Book("10:00", "Анна")
	if _, err := s.Move("10:00", "12:00"); !errors.Is(err, ErrNotFound) {
		t.Errorf("перенос в несуществующий слот: %v", err)
	}
	client, err := s.Move("10:00", "11:00")
	if err != nil || client != "Анна" {
		t.Fatalf("перенос: %q, %v", client, err)
	}
	if free, _ := s.Free(); free != 1 {
		t.Errorf("свободно %d, ждали 1", free)
	}
}

func TestConcurrentAdd(t *testing.T) {
	s, _ := New(&MemoryStorage{})
	var wg sync.WaitGroup
	for h := 0; h < 20; h++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Add(fmt.Sprintf("%02d:00", h))
		}()
	}
	wg.Wait()
	if _, total := s.Free(); total != 20 {
		t.Errorf("слотов %d, ждали 20", total)
	}
}
