package storage

import (
	"encoding/json"
	"errors"
	"os"
	"sync"

	"meme-voice-bot/internal/model"
)

type JSONVoiceStorage struct {
	filePath string
	mu       sync.Mutex
}

func NewJSONVoiceStorage(path string) *JSONVoiceStorage {
	return &JSONVoiceStorage{
		filePath: path,
	}
}

func (s *JSONVoiceStorage) load() ([]model.Voice, error) {
	if _, err := os.Stat(s.filePath); os.IsNotExist(err) {
		return []model.Voice{}, nil
	}

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return nil, err
	}

	var voices []model.Voice
	if len(data) == 0 {
		return []model.Voice{}, nil
	}

	err = json.Unmarshal(data, &voices)
	return voices, err
}

func (s *JSONVoiceStorage) saveAll(voices []model.Voice) error {
	data, err := json.MarshalIndent(voices, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filePath, data, 0644)
}

func (s *JSONVoiceStorage) Save(voice model.Voice) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	voices, err := s.load()
	if err != nil {
		return err
	}

	voices = append(voices, voice)
	return s.saveAll(voices)
}

func (s *JSONVoiceStorage) GetAll() ([]model.Voice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.load()
}

func (s *JSONVoiceStorage) GetByID(id string) (*model.Voice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	voices, err := s.load()
	if err != nil {
		return nil, err
	}

	for _, v := range voices {
		if v.ID == id {
			return &v, nil
		}
	}

	return nil, errors.New("voice not found")
}

func (s *JSONVoiceStorage) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	voices, err := s.load()
	if err != nil {
		return err
	}

	filtered := make([]model.Voice, 0)
	for _, v := range voices {
		if v.ID != id {
			filtered = append(filtered, v)
		}
	}

	return s.saveAll(filtered)
}
