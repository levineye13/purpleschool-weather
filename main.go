package main

import (
	"flag"
	"fmt"
	"purpleschool/weather/geo"
	"purpleschool/weather/weather"
)

func main() {
	city := flag.String("city", "", "Город пользователя")

  flag.Parse()

  geo, err := geo.GetLocation(*city)

  if err != nil {
    fmt.Println(err.Error())
    return 
  }
  
  weatherData, err := weather.GetWeather(geo, 1)

  if err != nil {
    fmt.Println(err.Error())
    return
  }

  fmt.Println(string(weatherData))
}