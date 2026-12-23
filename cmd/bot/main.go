package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"weatherbot/internal/config"
	"weatherbot/internal/telegram"
	"weatherbot/internal/weather"
)

func main() {
	conf, err := config.LoadConfig()
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}
	log.Printf("configuration load successfully:\nURL: %s\nTimeout: %v", conf.URL, conf.TimeoutHTTP)

	client := weather.NewClient(conf.URL, conf.TimeoutHTTP)

	ctxWithInterrupt, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	bott, err := telegram.New(conf.Token, client)
	if err != nil {
		log.Println("Ошибка при создании бота", err)
		os.Exit(1)
	}
	log.Println("Бот запущен")
	bott.Start(ctxWithInterrupt)

}
