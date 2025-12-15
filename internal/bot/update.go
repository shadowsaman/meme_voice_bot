package bot

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

func (a *App) handleUpdate(update tgbotapi.Update) {
	switch {
	case update.Message != nil:
		a.handleMessage(update.Message)

	case update.CallbackQuery != nil:
		a.handleCallback(update.CallbackQuery)
	}
}
