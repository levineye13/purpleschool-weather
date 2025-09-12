package weather

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"purpleschool/weather/geo"
	"strconv"
)

const weatherApiUrl = "https://wttr.in"

func GetWeather(geo *geo.Geo, format int) (string, error) {
  baseUrl, err := url.Parse(weatherApiUrl + "/" + geo.City)

  if err != nil {
    return "", err;
  }

  params := url.Values{}

  params.Add("format", strconv.Itoa(format))

  baseUrl.RawQuery = params.Encode()

  res, err := http.Get(baseUrl.String())

  if err != nil {
    return "", err;
  }

  if res.StatusCode != 200 {
    errMessage := fmt.Sprintf("Request error code %d", res.StatusCode)
    return "", errors.New(errMessage)
  }

  body, err:= io.ReadAll(res.Body)

  if err != nil {
    return "", err;
  }

  return string(body), nil;
}