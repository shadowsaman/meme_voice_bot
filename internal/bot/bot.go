package bot

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"meme-voice-bot/internal/service"
	"meme-voice-bot/internal/state"
	"meme-voice-bot/internal/storage"
)

type App struct {
	bot          *tgbotapi.BotAPI
	voiceService *service.VoiceService
	addVoiceFSM  *state.AddVoiceFSM
}

func New(token string) (*App, error) {
	b, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}

	voiceStorage := storage.NewJSONVoiceStorage("data/voices.json")
	voiceService := service.NewVoiceService(voiceStorage)

	return &App{
		bot:          b,
		voiceService: voiceService,
		addVoiceFSM:  state.NewAddVoiceFSM(),
	}, nil
}
