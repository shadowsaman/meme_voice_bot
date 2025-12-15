package bot

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (a *App) handleCallback(cb *tgbotapi.CallbackQuery) {
	// ✅ Always answer callback query (remove "loading..." in UI)
	_, _ = a.bot.Request(
		tgbotapi.NewCallback(cb.ID, ""),
	)

	// Temporary response (will be replaced later)
	msg := tgbotapi.NewMessage(
		cb.Message.Chat.ID,
		"Button clicked 👍",
	)

	a.bot.Send(msg)
}
