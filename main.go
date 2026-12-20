package main

import (
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	apiRoot          = "/guess/api/"
	defaultContinent = "oceania"
)

// Currency of a country
type Currency struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

// Country as saved in countries.json by tools/update-countries.py
type Country struct {
	Name         string     `json:"name"`
	Capital      string     `json:"capital"`
	Currencies   []Currency `json:"currencies"`
	Population   int64      `json:"population"`
	Region       string     `json:"region"`
	Subregion    string     `json:"subregion"`
	Latlng       []float64  `json:"latlng"`
	Flag         string     `json:"flag"`
	Alpha2Code   string     `json:"alpha2Code"`
	Alpha3Code   string     `json:"alpha3Code"`
	CallingCodes []string   `json:"callingCodes"`
}

// RequestParameters repeats what was asked
type RequestParameters struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Response is the answer to every API call
type Response struct {
	Found             bool              `json:"found"`
	Message           string            `json:"message"`
	Results           []Country         `json:"results"`
	RequestParameters RequestParameters `json:"requestParameters"`
}

var flagName = regexp.MustCompile(`^[a-z]{3}\.svg$`)

func loadCountries(path string) ([]Country, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var countries []Country
	err = json.Unmarshal(data, &countries)
	return countries, err
}

func send(w http.ResponseWriter, status int, response Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println(err)
	}
}

// sendMatches answers with the countries that match, or with a message when there are none
func sendMatches(w http.ResponseWriter, countries []Country, asked RequestParameters, message string, match func(Country) bool) {
	response := Response{Results: []Country{}, RequestParameters: asked}
	for _, country := range countries {
		if match(country) {
			response.Results = append(response.Results, country)
		}
	}
	response.Found = len(response.Results) > 0
	if !response.Found {
		response.Message = message
	}
	send(w, http.StatusOK, response)
}

func newHandler(countries []Country, flagsDir string) http.Handler {
	sendContinent := func(w http.ResponseWriter, name string) {
		sendMatches(w, countries, RequestParameters{"continent", name}, "Continent not found", func(c Country) bool {
			return strings.EqualFold(c.Region, name)
		})
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			send(w, http.StatusMethodNotAllowed, Response{Message: "Method not allowed"})
			return
		}

		parts := strings.Split(strings.TrimPrefix(r.URL.Path, apiRoot), "/")
		switch {
		case !strings.HasPrefix(r.URL.Path, apiRoot):
		case len(parts) == 1 && parts[0] == "countries":
			sendContinent(w, defaultContinent)
			return
		case len(parts) == 2 && parts[0] == "countries":
			sendMatches(w, countries, RequestParameters{"country", parts[1]}, "Country not found", func(c Country) bool {
				return strings.EqualFold(c.Alpha2Code, parts[1])
			})
			return
		case len(parts) == 2 && parts[0] == "continents":
			sendContinent(w, parts[1])
			return
		case len(parts) == 2 && parts[0] == "flags" && flagName.MatchString(parts[1]):
			path := flagsDir + "/" + parts[1]
			if _, err := os.Stat(path); err == nil {
				w.Header().Set("Content-Type", "image/svg+xml")
				w.Header().Set("Cache-Control", "public, max-age=604800")
				http.ServeFile(w, r, path)
				return
			}
		}
		send(w, http.StatusNotFound, Response{Message: "Resource not found"})
	})
}

func main() {
	countries, err := loadCountries("countries.json")
	if err != nil {
		log.Fatalf("Cannot read the countries: %v", err)
	}

	address := "127.0.0.1:8087"
	if len(os.Args) > 1 {
		address = os.Args[1]
	}
	server := &http.Server{
		Addr:         address,
		Handler:      newHandler(countries, "flags"),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
	log.Printf("%d countries, listening on %s", len(countries), address)
	log.Fatal(server.ListenAndServe())
}
