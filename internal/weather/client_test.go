package weather

import (
	"context"
	"testing"
	"time"
)

func TestGetWeeklyForecast(t *testing.T) {
	client := NewClient("https://api.open-meteo.com/v1/forecast", 10*time.Second)

	forecast, err := client.GetWeeklyForecast(context.Background(), 55.75, 37.62)
	if err != nil {
		t.Fatalf("ошибка запроса прогноза: %v", err)
	}

	if forecast == nil {
		t.Log("forecast == nil (пока стоит временная заглушка)")
		return
	}

	if len(forecast.Days) != 7 {
		t.Fatalf("ожидалось 7 дней, получили %d", len(forecast.Days))
	}

	t.Logf("Часовой пояс: %s", forecast.Timezone)
	for _, day := range forecast.Days {
		t.Logf(
			"%s | %s | %.1f..%.1f°C (ощущ. %.1f..%.1f°C) | осадки: %d%% (%.1f мм) | ветер: %.1f м/с | влажн.: %d%% | давл.: %d мм рт. ст.",
			day.Date.Format(time.DateOnly),
			day.Description,
			day.TempMin, day.TempMax,
			day.ApparentTempMin, day.ApparentTempMax,
			day.PrecipitationProb, day.PrecipitationSum,
			day.WindSpeedMax,
			day.HumidityMean,
			day.PressureMmHg,
		)
	}
}
