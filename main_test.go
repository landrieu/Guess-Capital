package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"
)

func TestAPI(t *testing.T) {
	countries, err := loadCountries("countries.json")
	if err != nil {
		t.Fatal(err)
	}
	handler := newHandler(countries, "flags")

	get := func(method, path string) (*httptest.ResponseRecorder, Response) {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
		var response Response
		json.Unmarshal(recorder.Body.Bytes(), &response)
		return recorder, response
	}

	// Every continent of the game needs more countries than the 10 questions
	for _, continent := range []string{"africa", "americas", "asia", "europe", "oceania"} {
		_, response := get("GET", "/guess/api/continents/"+continent)
		if len(response.Results) < 20 || response.RequestParameters.Value != continent {
			t.Errorf("%s: %d countries", continent, len(response.Results))
		}
	}
	for _, country := range countries {
		if country.Name == "" || country.Capital == "" {
			t.Errorf("incomplete: %+v", country)
		}
		if recorder, _ := get("GET", country.Flag); recorder.Code != 200 || recorder.Header().Get("Content-Type") != "image/svg+xml" {
			t.Errorf("flag of %s: %d", country.Name, recorder.Code)
		}
	}
	if _, response := get("GET", "/guess/api/countries"); response.RequestParameters.Value != "oceania" || !response.Found {
		t.Error("default continent")
	}
	if _, response := get("GET", "/guess/api/countries/FR"); len(response.Results) != 1 || response.Results[0].Capital != "Paris" {
		t.Error("France")
	}
	if recorder, response := get("GET", "/guess/api/continents/atlantis"); recorder.Code != 200 || response.Found || response.Message == "" {
		t.Error("unknown continent")
	}
	if _, err := os.Stat("main.go"); err != nil {
		t.Fatal(err)
	}
	for path, status := range map[string]int{"/": 404, "/guess/api/": 404, "/guess/api/flags/../main.go": 404, "/guess/api/flags/zzz.svg": 404, "/guess/api/flags/": 404} {
		if recorder, _ := get("GET", path); recorder.Code != status {
			t.Errorf("%s: %d", path, recorder.Code)
		}
	}
	if recorder, _ := get("POST", "/guess/api/countries"); recorder.Code != 405 {
		t.Error("POST")
	}
}
