package geo_test

import (
	"purpleschool/weather/geo"
	"testing"
)

func TestGetLocation(t *testing.T) {
  city := "London"

  expected := geo.Geo{
    City: "London",
  }

  geoData, error := geo.GetLocation(city)

  if error != nil {
    t.Error(error.Error())
  }

  if geoData.City != expected.City {
    t.Errorf("Получено %v, ожидалось %v", geoData, expected)
  }
}