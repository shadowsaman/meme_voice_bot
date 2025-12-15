package service

import (
	"errors"
	"strings"

	"github.com/google/uuid"

	"meme-voice-bot/internal/model"
	"meme-voice-bot/internal/storage"
)

type VoiceService struct {
	storage storage.VoiceStorage
}

func NewVoiceService(storage storage.VoiceStorage) *VoiceService {
	return &VoiceService{
		storage: storage,
	}
}

func (s *VoiceService) AddVoice(title, fileID string) (*model.Voice, error) {
	title = strings.TrimSpace(title)

	if title == "" {
		return nil, errors.New("title cannot be empty")
	}

	if fileID == "" {
		return nil, errors.New("fileID cannot be empty")
	}

	voice := model.Voice{
		ID:     uuid.NewString(),
		Title: title,
		FileID: fileID,
	}

	if err := s.storage.Save(voice); err != nil {
		return nil, err
	}

	return &voice, nil
}

func (s *VoiceService) ListVoices() ([]model.Voice, error) {
	return s.storage.GetAll()
}

func (s *VoiceService) GetVoice(id string) (*model.Voice, error) {
	return s.storage.GetByID(id)
}

func (s *VoiceService) DeleteVoice(id string) error {
	return s.storage.Delete(id)
}
