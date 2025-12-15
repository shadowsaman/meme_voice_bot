package bot

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	statePkg "meme-voice-bot/internal/state"

)

func (a *App) handleMessage(msg *tgbotapi.Message) {
	userID := msg.From.ID

	// Commands
	if msg.IsCommand() {
		switch msg.Command() {

		case "start":
			a.bot.Send(tgbotapi.NewMessage(
				msg.Chat.ID,
				"🎵 Voice Bot is running\nUse /addvoice to add sounds",
			))

		case "addvoice":
			a.addVoiceFSM.Start(userID)

			a.bot.Send(tgbotapi.NewMessage(
				msg.Chat.ID,
				"Send voice title (e.g. OH MY GOD)",
			))
		}
		return
	}

	// FSM flow
	a.handleAddVoiceFSM(msg)
}

func (a *App) handleAddVoiceFSM(msg *tgbotapi.Message) {
	userID := msg.From.ID

	state, ok := a.addVoiceFSM.Get(userID)
	if !ok {
		return
	}

	switch state.Step {

	case statePkg.StepWaitingForTitle:
		if msg.Text == "" {
			a.bot.Send(tgbotapi.NewMessage(
				msg.Chat.ID,
				"❌ Please send text for the title",
			))
			return
		}

		state.Title = msg.Text
		state.Step = statePkg.StepWaitingForVoice

		a.bot.Send(tgbotapi.NewMessage(
			msg.Chat.ID,
			"Now send the voice message 🎙️",
		))

	case statePkg.StepWaitingForVoice:
		if msg.Voice == nil {
			a.bot.Send(tgbotapi.NewMessage(
				msg.Chat.ID,
				"❌ Please send a voice message",
			))
			return
		}

		_, err := a.voiceService.AddVoice(
			state.Title,
			msg.Voice.FileID,
		)
		if err != nil {
			a.bot.Send(tgbotapi.NewMessage(
				msg.Chat.ID,
				"❌ Failed to save voice",
			))
			return
		}

		a.addVoiceFSM.Finish(userID)

		a.bot.Send(tgbotapi.NewMessage(
			msg.Chat.ID,
			"✅ Voice saved successfully!",
		))
	}
}
