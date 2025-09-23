package weather_test

import (
	"errors"
	"purpleschool/weather/geo"
	"purpleschool/weather/weather"
	"strings"
	"testing"
)

func TestGetWeather(t *testing.T) {
  geo := geo.Geo{
    City: "London",
  }

  weatherData, error := weather.GetWeather(&geo, 3)

  if error != nil {
    t.Error(error.Error())
  }

  if !strings.Contains(string(weatherData), geo.City) {
    t.Errorf("Получено %s, ожидалось %s", weatherData, geo.City)
  }
}

func TestGetWeatherWrongFormat(t *testing.T) {
  format := 101

  geo := geo.Geo{
    City: "London",
  }

  _, error := weather.GetWeather(&geo, format)

  if !errors.Is(error, weather.ErrWrongFormat) {
    t.Errorf("Получено %s, ожидалось %s", error, weather.ErrWrongFormat)
  }
}