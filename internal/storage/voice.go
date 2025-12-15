package storage

import "meme-voice-bot/internal/model"

type VoiceStorage interface {
	Save(voice model.Voice) error
	GetAll() ([]model.Voice, error)
	GetByID(id string) (*model.Voice, error)
	Delete(id string) error
}
