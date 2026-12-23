package telegram

import (
	"context"
	"log"
	"weatherbot/internal/weather"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type WeatherProvider interface {
	GetWeeklyForecast(ctx context.Context, latitude, longitude float64) (*weather.Forecast, error)
}
type Bot struct {
	api     *tgbotapi.BotAPI
	weather WeatherProvider
}

func New(token string, weather WeatherProvider) (*Bot, error) {
	botApi, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}
	botUsername := botApi.Self.UserName
	log.Println(botUsername)
	return &Bot{
		api:     botApi,
		weather: weather,
	}, nil
}

func (b *Bot) Start(ctx context.Context) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30

	updates := b.api.GetUpdatesChan(u)

	for {
		select {
		case <-ctx.Done():
			b.api.StopReceivingUpdates()
			log.Println("бот остановлен")
			return
		case update, ok := <-updates:
			if !ok {
				log.Println("Канал закрыт")
				return
			}
			b.handleUpdateMux(ctx, update)
		}
	}

}
