package main

import (
	"log"
	"os"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		log.Fatal("BOT_TOKEN is not set")
	}

	store := LoadStore("state.gob")

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal(err)
	}

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	keyboard := defaultKeyboard()

	for update := range updates {
		if update.Message == nil {
			continue
		}

		chatID := update.Message.Chat.ID
		text := update.Message.Text
		user := store.Get(chatID)

		switch {
		case text == "/start":
			msg := tgbotapi.NewMessage(
				chatID,
				"Hi! My name is Doctor Botter. Tell me something about yourself.",
			)
			msg.ReplyMarkup = keyboard
			bot.Send(msg)
			user.Step = CHOOSING

		case text == "Done":
			msg := tgbotapi.NewMessage(
				chatID,
				"I learned these facts about you:"+FactsToString(user.Data),
			)
			msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
			bot.Send(msg)
			store.Delete(chatID)

		default:
			handleConversation(bot, chatID, text, user, keyboard)
		}

		store.Save()
	}
}

func defaultKeyboard() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Age"),
			tgbotapi.NewKeyboardButton("Favourite colour"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Number of siblings"),
			tgbotapi.NewKeyboardButton("Something else..."),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Done"),
		),
	)
}

func handleConversation(
	bot *tgbotapi.BotAPI,
	chatID int64,
	text string,
	user *UserState,
	kb tgbotapi.ReplyKeyboardMarkup,
) {
	msg := tgbotapi.NewMessage(chatID, "")

	switch user.Step {

	case CHOOSING:
		if text == "Something else..." {
			msg.Text = "Send me the category name"
			user.Step = TYPING_CHOICE
		} else {
			user.Choice = strings.ToLower(text)
			msg.Text = "Your " + user.Choice + "?"
			user.Step = TYPING_REPLY
		}

	case TYPING_CHOICE:
		user.Choice = strings.ToLower(text)
		msg.Text = "Tell me about " + user.Choice
		user.Step = TYPING_REPLY

	case TYPING_REPLY:
		user.Data[user.Choice] = strings.ToLower(text)
		user.Choice = ""
		msg.Text = "Got it!" + FactsToString(user.Data)
		msg.ReplyMarkup = kb
		user.Step = CHOOSING
	}

	bot.Send(msg)
}
