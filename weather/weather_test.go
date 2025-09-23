package weather_test

import (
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

  weather := string(weatherData)

  if !strings.Contains(weather, geo.City) {
    t.Errorf("Получено %s, ожидалось %s", weather, geo.City)
  }
}