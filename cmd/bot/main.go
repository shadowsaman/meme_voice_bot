package main

import (
	"log"
	"os"

	"meme-voice-bot/internal/bot"
)

func main() {
	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		log.Fatal("BOT_TOKEN is not set")
	}

	app, err := bot.New(token)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("🤖 Voice bot started")
	app.Start()
}
