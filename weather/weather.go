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

var ErrWrongFormat = errors.New("FORMAT_ERROR")

func GetWeather(geo *geo.Geo, format int) ([]byte, error) {
  if format < 1 || format > 4 {
    return nil, ErrWrongFormat
  }

  baseUrl, err := url.Parse(weatherApiUrl + "/" + geo.City)

  if err != nil {
    return nil, err;
  }

  params := url.Values{}

  params.Add("format", strconv.Itoa(format))

  baseUrl.RawQuery = params.Encode()

  res, err := http.Get(baseUrl.String())

  if err != nil {
    return nil, err;
  }

  if res.StatusCode != 200 {
    errMessage := fmt.Sprintf("Request error code %d", res.StatusCode)
    return nil, errors.New(errMessage)
  }

  body, err:= io.ReadAll(res.Body)

  if err != nil {
    return nil, err;
  }

  return body, nil;
}