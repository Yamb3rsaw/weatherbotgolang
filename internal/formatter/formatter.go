package formatter

import (
	"fmt"
	"strings"
	"time"
	"weatherbot/internal/weather"
)

func FormatWeeklyForecast(forecast *weather.Forecast) string {
	if forecast == nil || len(forecast.Days) == 0 {
		return "Нет данных о прогнозе"
	}
	builder := strings.Builder{}

	fmt.Fprintf(&builder, "<b>Прогноз погоды на 7 дней</b> (%s)\n\n", forecast.Timezone)

	for _, day := range forecast.Days {
		if day == nil {
			continue
		}

		weekDay := weekDayConverter(day.Date.Weekday())
		dateStr := day.Date.Format("02.01")

		fmt.Fprintf(&builder, "<b>%s, %s</b> — %s\n", weekDay, dateStr, day.Description)
		fmt.Fprintf(
			&builder,
			"Температура от %+.1f до %+.1f°C (ощущается как %+.1f..%+.1f°C)\n",
			day.TempMin, day.TempMax,
			day.ApparentTempMin, day.ApparentTempMax,
		)
		fmt.Fprintf(
			&builder,
			"Осадки: %d%% (%.1f мм) | Ветер %.1f м/с | Влажность %d%% | Давление %d мм рт. ст.\n\n",
			day.PrecipitationProb, day.PrecipitationSum,
			day.WindSpeedMax,
			day.HumidityMean,
			day.PressureMmHg,
		)
	}

	return strings.TrimSpace(builder.String())
}

func weekDayConverter(day time.Weekday) string {
	switch day {
	case time.Sunday:
		return "Воскресенье"
	case time.Monday:
		return "Понедельник"
	case time.Tuesday:
		return "Вторник"
	case time.Wednesday:
		return "Среда"
	case time.Thursday:
		return "Четверг"
	case time.Friday:
		return "Пятница"
	case time.Saturday:
		return "Суббота"
	default:
		return "Не знаю такой день"
	}
}
