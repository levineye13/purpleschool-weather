package geo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type Geo struct {
	City string `json:"city"`
}

type CountriesCheckRes struct {
  Err bool `json:"error"`
}

const geoApiUrl = "https://ipapi.co/json/"
const populationApiUrl = "https://countriesnow.space/api/v0.1/countries/population/cities"

func GetLocation(city string) (*Geo, error) {
  if city != "" {
    isCity := checkCity(city)

    if !isCity {
      return nil, errors.New("CITY_NOT_FOUND")
    }

    return &Geo{
      City: city,
    }, nil
  }

	res, err := http.Get(geoApiUrl)

  if err != nil {
    return nil, err
  }

  if res.StatusCode != 200 {
    formatedErr := fmt.Sprintf("Request error %d", res.StatusCode)
    return nil, errors.New(formatedErr)
  }

  body, err := io.ReadAll(res.Body)

  if err != nil {
    return nil, err
  }

  var geo Geo

  err = json.Unmarshal(body, &geo)

  if err != nil {
    return nil, err
  }

  return &geo, nil
}

func checkCity(city string) bool {
  body, err := json.Marshal(map[string]string{
    "city": city,
  })

  if err != nil {
    return false
  }

	res, err := http.Post(populationApiUrl, "application/json", bytes.NewBuffer(body))

  if err != nil {
    return false
  }

  if res.StatusCode < 200 || res.StatusCode > 299 {
    return false
  }

  resData, err := io.ReadAll(res.Body)

  if err != nil {
    return false
  }

  var countriesRes *CountriesCheckRes

  err = json.Unmarshal(resData, &countriesRes)
  
  if err != nil {
    return false
  }

  return !countriesRes.Err
}