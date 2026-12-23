package telegram

import (
	"context"
	"fmt"
	"log"
	"weatherbot/internal/formatter"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *Bot) handleUpdateMux(ctx context.Context, update tgbotapi.Update) {
	if update.Message == nil {
		log.Println("пришел nil в updateHandler")
		return
	}
	if update.Message.IsCommand() && update.Message.Command() == "start" {
		b.handleStart(update.Message)
	} else if update.Message.Location != nil {
		b.handleLocation(ctx, update.Message)
	} else {
		b.handleDefault(update.Message)
	}

}

func (b *Bot) handleStart(msg *tgbotapi.Message) {
	buttonLocation := tgbotapi.NewKeyboardButtonLocation("Отправить геолокацию")
	keyboardButtonLoc := tgbotapi.NewKeyboardButtonRow(buttonLocation)
	keyboard := tgbotapi.NewReplyKeyboard(keyboardButtonLoc)
	keyboard.ResizeKeyboard = true

	messageConf := tgbotapi.NewMessage(msg.Chat.ID, "Приветствую, ожидайте!")
	messageConf.ReplyMarkup = keyboard

	_, err := b.api.Send(messageConf)
	if err != nil {
		log.Println(err)
	}
}

func (b *Bot) handleLocation(ctx context.Context, msg *tgbotapi.Message) {
	lat := msg.Location.Latitude
	lon := msg.Location.Longitude
	respStr := fmt.Sprintf("Корды получил:\nШирота: %f\nДолгота: %f", lat, lon)
	message := tgbotapi.NewMessage(msg.Chat.ID, respStr)

	_, err := b.api.Send(message)
	if err != nil {
		log.Println(err)
	}

	forecast, err := b.weather.GetWeeklyForecast(ctx, lat, lon)
	if err != nil {
		log.Println("error GetWeeklyForecast: ", err)
		errMess := tgbotapi.NewMessage(msg.Chat.ID, "Не удалось получить данные о погоде, попробуйте позже")
		_, err = b.api.Send(errMess)
		if err != nil {
			log.Println("ошибка отправки сообщения", err)
		}
		return
	}
	forecastStr := formatter.FormatWeeklyForecast(forecast)
	mess := tgbotapi.NewMessage(msg.Chat.ID, forecastStr)
	mess.ParseMode = tgbotapi.ModeHTML
	_, err = b.api.Send(mess)
	if err != nil {
		log.Println(err)
	}

}

func (b *Bot) handleDefault(msg *tgbotapi.Message) {
	messConf := tgbotapi.NewMessage(msg.Chat.ID, "Нажмите на кнопку")
	_, err := b.api.Send(messConf)
	if err != nil {
		log.Println(err)
	}
}
