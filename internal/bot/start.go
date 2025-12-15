package bot

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

func (a *App) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := a.bot.GetUpdatesChan(u)

	for update := range updates {
		a.handleUpdate(update)
	}
}
