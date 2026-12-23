package weather

import "time"

type openMeteoResponse struct {
	Timezone string
	Daily    daily
}
type daily struct {
	Time                 []string  `json:"time"`
	Weather              []int     `json:"weather_code"`
	TempMin              []float64 `json:"temperature_2m_min"`            // Мин. темп.
	TempMax              []float64 `json:"temperature_2m_max"`            // Макс. темп.
	ApparentTempMin      []float64 `json:"apparent_temperature_min"`      // Мин. ощущаемая темп.
	ApparentTempMax      []float64 `json:"apparent_temperature_max"`      // Макс. ощущаемая темп.
	PrecipitationProbMax []float64 `json:"precipitation_probability_max"` // Макс. вероятность осадков
	PrecipitationSum     []float64 `json:"precipitation_sum"`             // Суммарное количество осадков в мм
	WindSpeedMax         []float64 `json:"wind_speed_10m_max"`            // Макс. скорость ветра
	SurfacePressureMean  []float64 `json:"surface_pressure_mean"`         // Среднее атм. давление
	RelativeHumidityMean []float64 `json:"relative_humidity_2m_mean"`     // Средняя относительная влажность воздуха
}

type DayForecast struct {
	Date              time.Time
	WeatherCode       int
	Description       string
	TempMin           float64
	TempMax           float64
	ApparentTempMin   float64
	ApparentTempMax   float64
	PrecipitationProb int
	PrecipitationSum  float64
	WindSpeedMax      float64
	PressureMmHg      int
	HumidityMean      int
}

type Forecast struct {
	Timezone string
	Days     []*DayForecast
}
