package main

import (
	"encoding/json"
	"errors"
	"os"
)

type Storage[T any] struct {
	FileName string
}

func NewStorage[T any](filename string) *Storage[T] {
	//err := os.WriteFile(j=)
	return &Storage[T]{FileName: filename}
}

func (s *Storage[T]) Save(data T) error {
	fileData, err := json.MarshalIndent(data, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(s.FileName, fileData, 0644)
}

func (s Storage[T]) Read(data *T) error {
	fileData, err := os.ReadFile(s.FileName)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			defaultJson := []byte("[]")
			if writeErr := os.WriteFile(s.FileName, defaultJson, 0644); writeErr != nil {
				return writeErr
			}
			return json.Unmarshal(defaultJson, data)
		}
		return err
	}
	if len(fileData) == 0 {
		return nil
	}
	return json.Unmarshal(fileData, data)
}
