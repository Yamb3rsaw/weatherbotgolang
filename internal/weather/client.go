package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	forecastDays  = "7"
	windSpeedUnit = "ms"
	hPaToMmHg     = 0.75006
)

var dailyMetrics = strings.Join([]string{
	"weather_code",
	"temperature_2m_min",
	"temperature_2m_max",
	"apparent_temperature_min",
	"apparent_temperature_max",
	"precipitation_probability_max",
	"precipitation_sum",
	"wind_speed_10m_max",
	"surface_pressure_mean",
	"relative_humidity_2m_mean",
}, ",")

type Client struct {
	baseURL string
	client  *http.Client
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) GetWeeklyForecast(ctx context.Context, latitude, longitude float64) (*Forecast, error) {
	requestURL, err := c.buildForecastURL(latitude, longitude)
	if err != nil {
		return nil, fmt.Errorf("build forecast url: %w", err)
	}

	raw, err := c.fetchRawForecast(ctx, requestURL)
	if err != nil {
		return nil, err
	}

	if err := validateDailyData(raw.Daily); err != nil {
		return nil, err
	}

	return mapToForecast(raw)
}

func (c *Client) buildForecastURL(latitude, longitude float64) (string, error) {
	parsedURL, err := url.Parse(c.baseURL)
	if err != nil {
		return "", err
	}

	query := parsedURL.Query()
	query.Set("latitude", strconv.FormatFloat(latitude, 'f', 4, 64))
	query.Set("longitude", strconv.FormatFloat(longitude, 'f', 4, 64))
	query.Set("daily", dailyMetrics)
	query.Set("wind_speed_unit", windSpeedUnit)
	query.Set("timezone", "auto")
	query.Set("forecast_days", forecastDays)

	parsedURL.RawQuery = query.Encode()
	return parsedURL.String(), nil
}

func (c *Client) fetchRawForecast(ctx context.Context, requestURL string) (*openMeteoResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected http status: %d", resp.StatusCode)
	}

	var openMeteo openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&openMeteo); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &openMeteo, nil
}

func validateDailyData(d daily) error {
	daysCount := len(d.Time)
	if daysCount == 0 {
		return errors.New("empty forecast")
	}

	lengths := []int{
		len(d.ApparentTempMax),
		len(d.ApparentTempMin),
		len(d.PrecipitationProbMax),
		len(d.PrecipitationSum),
		len(d.RelativeHumidityMean),
		len(d.SurfacePressureMean),
		len(d.TempMax),
		len(d.TempMin),
		len(d.Weather),
		len(d.WindSpeedMax),
	}

	for _, length := range lengths {
		if length != daysCount {
			return errors.New("mismatch count of data, invalid api response")
		}
	}

	return nil
}

func mapToForecast(raw *openMeteoResponse) (*Forecast, error) {
	d := raw.Daily
	daysCount := len(d.Time)
	days := make([]*DayForecast, 0, daysCount)

	for i := range daysCount {
		date, err := time.Parse(time.DateOnly, d.Time[i])
		if err != nil {
			return nil, fmt.Errorf("parse date %q: %w", d.Time[i], err)
		}

		days = append(days, &DayForecast{
			Date:              date,
			WeatherCode:       d.Weather[i],
			Description:       DescribeWEatherCode(d.Weather[i]),
			TempMin:           math.Round(d.TempMin[i]),
			TempMax:           math.Round(d.TempMax[i]),
			ApparentTempMin:   math.Round(d.ApparentTempMin[i]),
			ApparentTempMax:   math.Round(d.ApparentTempMax[i]),
			PrecipitationProb: int(math.Round(d.PrecipitationProbMax[i])),
			PrecipitationSum:  d.PrecipitationSum[i],
			WindSpeedMax:      d.WindSpeedMax[i],
			PressureMmHg:      int(math.Round(hPaToMmHg * d.SurfacePressureMean[i])),
			HumidityMean:      int(math.Round(d.RelativeHumidityMean[i])),
		})
	}

	return &Forecast{
		Timezone: raw.Timezone,
		Days:     days,
	}, nil
}