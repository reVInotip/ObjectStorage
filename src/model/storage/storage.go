package storage

import (
	"log"
	"os"
	"sync"
)

type Storage struct {
	mu    sync.Mutex
	files map[string][]byte
}

func NewStorage() *Storage {
	// Проверяем наличие директории для хранения объектов
	if _, err := os.Stat(STORAGE_DIR); os.IsNotExist(err) {
		err := os.Mkdir(STORAGE_DIR, 0755)
		if err != nil {
			log.Fatalf("Ошибка создания директории %s: %v", STORAGE_DIR, err)
		}
	}

	return &Storage{
		files: make(map[string][]byte),
	}
}

func (s *Storage) Save(key string, data []byte) {
	s.mu.Lock() 
	defer s.mu.Unlock()

	s.files[key] = data

	err := os.WriteFile(STORAGE_DIR+"/"+key, data, 0644)
	if err != nil {
		log.Printf("Error occurred while saving file %s: %v", key, err)
	}
}

func (s *Storage) Load(key string) ([]byte, bool) {
	s.mu.Lock() 
	defer s.mu.Unlock()

	data, exists := s.files[key]
	if exists {
		return data, true
	}

	data, err := os.ReadFile(STORAGE_DIR + "/" + key)
	if err != nil {
		return nil, false
	}

	s.files[key] = data
	return data, true
}

func (s *Storage) GetKeys() ([]string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	keys := make([]string, 0, len(s.files))
	for key := range s.files {
		keys = append(keys, key)
	}

	return keys
}