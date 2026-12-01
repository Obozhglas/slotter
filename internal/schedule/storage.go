package schedule

import (
	"encoding/json"
	"errors"
	"os"
)

type Storage interface {
	Load() ([]Slot, error)
	Save(slots []Slot) error
}

type FileStorage struct {
	Path string
}

func (f FileStorage) Save(slots []Slot) error {
	data, err := json.MarshalIndent(slots, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(f.Path, data, 0o644)
}

func (f FileStorage) Load() ([]Slot, error) {
	data, err := os.ReadFile(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var slots []Slot
	if err := json.Unmarshal(data, &slots); err != nil {
		return nil, err
	}
	return slots, nil
}
