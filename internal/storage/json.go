package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type JSON[T any] struct {
	dir string
}

func NewJSON[T any](dir string) (*JSON[T], error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	return &JSON[T]{dir: dir}, nil
}

func (s *JSON[T]) Save(id string, value T) error {
	file, err := os.CreateTemp(s.dir, "record-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	err = json.NewEncoder(file).Encode(value)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}

	return os.Rename(file.Name(), filepath.Join(s.dir, id+".json"))
}

func (s *JSON[T]) Get(id string) (T, error) {
	var value T
	data, err := os.ReadFile(filepath.Join(s.dir, id+".json"))
	if err != nil {
		return value, err
	}
	err = json.Unmarshal(data, &value)
	return value, err
}

func (s *JSON[T]) All() ([]T, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	values := make([]T, 0)
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		value, err := s.Get(strings.TrimSuffix(entry.Name(), ".json"))
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}