package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type weatherResponse struct {
	Data struct {
		Values struct {
			Temperature         float64 `json:"temperature"`
			TemperatureApparent float64 `json:"temperatureApparent"`
			Humidity            float64 `json:"humidity"`
			WindSpeed           float64 `json:"windSpeed"`
			WindDirection       float64 `json:"windDirection"`
			WeatherCode         int     `json:"weatherCode"`
			WeatherCodeFullDay  *int    `json:"weatherCodeFullDay"`
			WeatherCodeDay      *int    `json:"weatherCodeDay"`
			WeatherCodeNight    *int    `json:"weatherCodeNight"`
			PrecipitationProb   float64 `json:"precipitationProbability"`
			UvIndex             float64 `json:"uvIndex"`
			Visibility          float64 `json:"visibility"`
			CloudCover          float64 `json:"cloudCover"`
		} `json:"values"`
	} `json:"data"`
	Location struct {
		Name string `json:"name"`
	} `json:"location"`
}

type weatherEntry struct {
	icon string
	desc string
}

// Tomorrow.io weather codes → icon + description
// Covers: weatherCode, weatherCodeFullDay, weatherCodeDay, weatherCodeNight
var weatherCodes = map[int]weatherEntry{
	// ── Unknown ──
	0: {"❓", "Unknown"},

	// ══════════════════════════════════════
	// weatherCode (basic 4-digit codes)
	// ══════════════════════════════════════

	// ── Clear / Cloudy ──
	1000: {"☀️", "Clear, Sunny"},
	1100: {"🌤️", "Mostly Clear"},
	1101: {"⛅", "Partly Cloudy"},
	1102: {"🌥️", "Mostly Cloudy"},
	1001: {"☁️", "Cloudy"},

	// ── Fog ──
	2000: {"🌫️", "Fog"},
	2100: {"🌫️", "Light Fog"},

	// ── Drizzle / Rain ──
	4000: {"🌧️", "Drizzle"},
	4001: {"🌧️", "Rain"},
	4200: {"🌦️", "Light Rain"},
	4201: {"🌧️", "Heavy Rain"},

	// ── Snow ──
	5000: {"🌨️", "Snow"},
	5001: {"🌨️", "Flurries"},
	5100: {"🌨️", "Light Snow"},
	5101: {"❄️", "Heavy Snow"},

	// ── Freezing ──
	6000: {"🧊", "Freezing Drizzle"},
	6001: {"🧊", "Freezing Rain"},
	6200: {"🧊", "Light Freezing Rain"},
	6201: {"🧊", "Heavy Freezing Rain"},

	// ── Ice Pellets ──
	7000: {"🧊", "Ice Pellets"},
	7101: {"🧊", "Heavy Ice Pellets"},
	7102: {"🧊", "Light Ice Pellets"},

	// ── Thunderstorm ──
	8000: {"⛈️", "Thunderstorm"},

	// ══════════════════════════════════════
	// weatherCodeFullDay (extended 4-digit)
	// ══════════════════════════════════════

	// ── Clear / Cloudy combos ──
	1103: {"🌤️", "Partly Cloudy and Mostly Clear"},

	// ── Fog combos ──
	2101: {"🌤️🌫️", "Mostly Clear and Light Fog"},
	2102: {"⛅🌫️", "Partly Cloudy and Light Fog"},
	2103: {"🌥️🌫️", "Mostly Cloudy and Light Fog"},
	2106: {"🌤️🌫️", "Mostly Clear and Fog"},
	2107: {"⛅🌫️", "Partly Cloudy and Fog"},
	2108: {"🌥️🌫️", "Mostly Cloudy and Fog"},

	// ── Drizzle combos ──
	4203: {"🌤️🌧️", "Mostly Clear and Drizzle"},
	4204: {"⛅🌧️", "Partly Cloudy and Drizzle"},
	4205: {"🌥️🌧️", "Mostly Cloudy and Drizzle"},

	// ── Light Rain combos ──
	4213: {"🌤️🌦️", "Mostly Clear and Light Rain"},
	4214: {"⛅🌦️", "Partly Cloudy and Light Rain"},
	4215: {"🌥️🌦️", "Mostly Cloudy and Light Rain"},

	// ── Rain combos ──
	4208: {"⛅🌧️", "Partly Cloudy and Rain"},
	4209: {"🌤️🌧️", "Mostly Clear and Rain"},
	4210: {"🌥️🌧️", "Mostly Cloudy and Rain"},

	// ── Heavy Rain combos ──
	4202: {"⛅🌧️", "Partly Cloudy and Heavy Rain"},
	4211: {"🌤️🌧️", "Mostly Clear and Heavy Rain"},
	4212: {"🌥️🌧️", "Mostly Cloudy and Heavy Rain"},

	// ── Flurries combos ──
	5115: {"🌤️🌨️", "Mostly Clear and Flurries"},
	5116: {"⛅🌨️", "Partly Cloudy and Flurries"},
	5117: {"🌥️🌨️", "Mostly Cloudy and Flurries"},

	// ── Light Snow combos ──
	5102: {"🌤️🌨️", "Mostly Clear and Light Snow"},
	5103: {"⛅🌨️", "Partly Cloudy and Light Snow"},
	5104: {"🌥️🌨️", "Mostly Cloudy and Light Snow"},
	5122: {"🌧️🌨️", "Drizzle and Light Snow"},

	// ── Snow combos ──
	5105: {"🌤️🌨️", "Mostly Clear and Snow"},
	5106: {"⛅🌨️", "Partly Cloudy and Snow"},
	5107: {"🌥️🌨️", "Mostly Cloudy and Snow"},

	// ── Heavy Snow combos ──
	5119: {"🌤️❄️", "Mostly Clear and Heavy Snow"},
	5120: {"⛅❄️", "Partly Cloudy and Heavy Snow"},
	5121: {"🌥️❄️", "Mostly Cloudy and Heavy Snow"},

	// ── Mixed Snow combos ──
	5108: {"🌧️🌨️", "Rain and Snow"},
	5110: {"🌧️🌨️", "Drizzle and Snow"},
	5112: {"🌨️🧊", "Snow and Ice Pellets"},
	5114: {"🌨️🧊", "Snow and Freezing Rain"},

	// ── Freezing Drizzle combos ──
	6002: {"⛅🧊", "Partly Cloudy and Freezing Drizzle"},
	6003: {"🌤️🧊", "Mostly Clear and Freezing Drizzle"},
	6004: {"🌥️🧊", "Mostly Cloudy and Freezing Drizzle"},
	6204: {"🌧️🧊", "Drizzle and Freezing Drizzle"},
	6206: {"🌦️🧊", "Light Rain and Freezing Drizzle"},

	// ── Light Freezing Rain combos ──
	6203: {"⛅🧊", "Partly Cloudy and Light Freezing Rain"},
	6205: {"🌤️🧊", "Mostly Clear and Light Freezing Rain"},
	6209: {"🌥️🧊", "Mostly Cloudy and Light Freezing Rain"},

	// ── Freezing Rain combos ──
	6212: {"🌧️🧊", "Drizzle and Freezing Rain"},
	6213: {"🌤️🧊", "Mostly Clear and Freezing Rain"},
	6214: {"⛅🧊", "Partly Cloudy and Freezing Rain"},
	6215: {"🌥️🧊", "Mostly Cloudy and Freezing Rain"},
	6220: {"🌦️🧊", "Light Rain and Freezing Rain"},
	6222: {"🌧️🧊", "Rain and Freezing Rain"},

	// ── Heavy Freezing Rain combos ──
	6202: {"⛅🧊", "Partly Cloudy and Heavy Freezing Rain"},
	6207: {"🌤️🧊", "Mostly Clear and Heavy Freezing Rain"},
	6208: {"🌥️🧊", "Mostly Cloudy and Heavy Freezing Rain"},

	// ── Light Ice Pellets combos ──
	7110: {"🌤️🧊", "Mostly Clear and Light Ice Pellets"},
	7111: {"⛅🧊", "Partly Cloudy and Light Ice Pellets"},
	7112: {"🌥️🧊", "Mostly Cloudy and Light Ice Pellets"},

	// ── Ice Pellets combos ──
	7105: {"🌧️🧊", "Drizzle and Ice Pellets"},
	7106: {"🧊🧊", "Freezing Rain and Ice Pellets"},
	7107: {"⛅🧊", "Partly Cloudy and Ice Pellets"},
	7108: {"🌤️🧊", "Mostly Clear and Ice Pellets"},
	7109: {"🌥️🧊", "Mostly Cloudy and Ice Pellets"},
	7115: {"🌦️🧊", "Light Rain and Ice Pellets"},
	7117: {"🌧️🧊", "Rain and Ice Pellets"},

	// ── Heavy Ice Pellets combos ──
	7103: {"🧊🧊", "Freezing Rain and Heavy Ice Pellets"},
	7113: {"🌤️🧊", "Mostly Clear and Heavy Ice Pellets"},
	7114: {"⛅🧊", "Partly Cloudy and Heavy Ice Pellets"},
	7116: {"🌥️🧊", "Mostly Cloudy and Heavy Ice Pellets"},

	// ── Thunderstorm combos ──
	8001: {"🌤️⛈️", "Mostly Clear and Thunderstorm"},
	8002: {"🌥️⛈️", "Mostly Cloudy and Thunderstorm"},
	8003: {"⛅⛈️", "Partly Cloudy and Thunderstorm"},

	// ══════════════════════════════════════
	// weatherCodeDay (5-digit, ends in 0)
	// ══════════════════════════════════════

	// ── Clear / Cloudy ──
	10000: {"☀️", "Clear, Sunny"},
	11000: {"🌤️", "Mostly Clear"},
	11010: {"⛅", "Partly Cloudy"},
	11020: {"🌥️", "Mostly Cloudy"},
	10010: {"☁️", "Cloudy"},
	11030: {"🌤️", "Partly Cloudy and Mostly Clear"},

	// ── Fog ──
	20000: {"🌫️", "Fog"},
	21000: {"🌫️", "Light Fog"},
	21010: {"🌤️🌫️", "Mostly Clear and Light Fog"},
	21020: {"⛅🌫️", "Partly Cloudy and Light Fog"},
	21030: {"🌥️🌫️", "Mostly Cloudy and Light Fog"},
	21060: {"🌤️🌫️", "Mostly Clear and Fog"},
	21070: {"⛅🌫️", "Partly Cloudy and Fog"},
	21080: {"🌥️🌫️", "Mostly Cloudy and Fog"},

	// ── Drizzle ──
	40000: {"🌧️", "Drizzle"},
	42030: {"🌤️🌧️", "Mostly Clear and Drizzle"},
	42040: {"⛅🌧️", "Partly Cloudy and Drizzle"},
	42050: {"🌥️🌧️", "Mostly Cloudy and Drizzle"},

	// ── Light Rain ──
	42000: {"🌦️", "Light Rain"},
	42130: {"🌤️🌦️", "Mostly Clear and Light Rain"},
	42140: {"⛅🌦️", "Partly Cloudy and Light Rain"},
	42150: {"🌥️🌦️", "Mostly Cloudy and Light Rain"},

	// ── Rain ──
	40010: {"🌧️", "Rain"},
	42080: {"⛅🌧️", "Partly Cloudy and Rain"},
	42090: {"🌤️🌧️", "Mostly Clear and Rain"},
	42100: {"🌥️🌧️", "Mostly Cloudy and Rain"},

	// ── Heavy Rain ──
	42010: {"🌧️", "Heavy Rain"},
	42020: {"⛅🌧️", "Partly Cloudy and Heavy Rain"},
	42110: {"🌤️🌧️", "Mostly Clear and Heavy Rain"},
	42120: {"🌥️🌧️", "Mostly Cloudy and Heavy Rain"},

	// ── Flurries ──
	50010: {"🌨️", "Flurries"},
	51150: {"🌤️🌨️", "Mostly Clear and Flurries"},
	51160: {"⛅🌨️", "Partly Cloudy and Flurries"},
	51170: {"🌥️🌨️", "Mostly Cloudy and Flurries"},

	// ── Light Snow ──
	51000: {"🌨️", "Light Snow"},
	51020: {"🌤️🌨️", "Mostly Clear and Light Snow"},
	51030: {"⛅🌨️", "Partly Cloudy and Light Snow"},
	51040: {"🌥️🌨️", "Mostly Cloudy and Light Snow"},
	51220: {"🌧️🌨️", "Drizzle and Light Snow"},

	// ── Snow ──
	50000: {"🌨️", "Snow"},
	51050: {"🌤️🌨️", "Mostly Clear and Snow"},
	51060: {"⛅🌨️", "Partly Cloudy and Snow"},
	51070: {"🌥️🌨️", "Mostly Cloudy and Snow"},

	// ── Heavy Snow ──
	51010: {"❄️", "Heavy Snow"},
	51190: {"🌤️❄️", "Mostly Clear and Heavy Snow"},
	51200: {"⛅❄️", "Partly Cloudy and Heavy Snow"},
	51210: {"🌥️❄️", "Mostly Cloudy and Heavy Snow"},

	// ── Mixed Snow ──
	51080: {"🌧️🌨️", "Rain and Snow"},
	51100: {"🌧️🌨️", "Drizzle and Snow"},
	51120: {"🌨️🧊", "Snow and Ice Pellets"},
	51140: {"🌨️🧊", "Snow and Freezing Rain"},

	// ── Freezing Drizzle ──
	60000: {"🧊", "Freezing Drizzle"},
	60020: {"⛅🧊", "Partly Cloudy and Freezing Drizzle"},
	60030: {"🌤️🧊", "Mostly Clear and Freezing Drizzle"},
	60040: {"🌥️🧊", "Mostly Cloudy and Freezing Drizzle"},
	62040: {"🌧️🧊", "Drizzle and Freezing Drizzle"},
	62060: {"🌦️🧊", "Light Rain and Freezing Drizzle"},

	// ── Light Freezing Rain ──
	62000: {"🧊", "Light Freezing Rain"},
	62030: {"⛅🧊", "Partly Cloudy and Light Freezing Rain"},
	62050: {"🌤️🧊", "Mostly Clear and Light Freezing Rain"},
	62090: {"🌥️🧊", "Mostly Cloudy and Light Freezing Rain"},

	// ── Freezing Rain ──
	60010: {"🧊", "Freezing Rain"},
	62120: {"🌧️🧊", "Drizzle and Freezing Rain"},
	62130: {"🌤️🧊", "Mostly Clear and Freezing Rain"},
	62140: {"⛅🧊", "Partly Cloudy and Freezing Rain"},
	62150: {"🌥️🧊", "Mostly Cloudy and Freezing Rain"},
	62200: {"🌦️🧊", "Light Rain and Freezing Rain"},
	62220: {"🌧️🧊", "Rain and Freezing Rain"},

	// ── Heavy Freezing Rain ──
	62010: {"🧊", "Heavy Freezing Rain"},
	62020: {"⛅🧊", "Partly Cloudy and Heavy Freezing Rain"},
	62070: {"🌤️🧊", "Mostly Clear and Heavy Freezing Rain"},
	62080: {"🌥️🧊", "Mostly Cloudy and Heavy Freezing Rain"},

	// ── Light Ice Pellets ──
	71020: {"🧊", "Light Ice Pellets"},
	71100: {"🌤️🧊", "Mostly Clear and Light Ice Pellets"},
	71110: {"⛅🧊", "Partly Cloudy and Light Ice Pellets"},
	71120: {"🌥️🧊", "Mostly Cloudy and Light Ice Pellets"},

	// ── Ice Pellets ──
	70000: {"🧊", "Ice Pellets"},
	71050: {"🌧️🧊", "Drizzle and Ice Pellets"},
	71060: {"🧊🧊", "Freezing Rain and Ice Pellets"},
	71070: {"⛅🧊", "Partly Cloudy and Ice Pellets"},
	71080: {"🌤️🧊", "Mostly Clear and Ice Pellets"},
	71090: {"🌥️🧊", "Mostly Cloudy and Ice Pellets"},
	71150: {"🌦️🧊", "Light Rain and Ice Pellets"},
	71170: {"🌧️🧊", "Rain and Ice Pellets"},

	// ── Heavy Ice Pellets ──
	71010: {"🧊", "Heavy Ice Pellets"},
	71030: {"🧊🧊", "Freezing Rain and Heavy Ice Pellets"},
	71130: {"🌤️🧊", "Mostly Clear and Heavy Ice Pellets"},
	71140: {"⛅🧊", "Partly Cloudy and Heavy Ice Pellets"},
	71160: {"🌥️🧊", "Mostly Cloudy and Heavy Ice Pellets"},

	// ── Thunderstorm ──
	80000: {"⛈️", "Thunderstorm"},
	80010: {"🌤️⛈️", "Mostly Clear and Thunderstorm"},
	80020: {"🌥️⛈️", "Mostly Cloudy and Thunderstorm"},
	80030: {"⛅⛈️", "Partly Cloudy and Thunderstorm"},

	// ══════════════════════════════════════
	// weatherCodeNight (5-digit, ends in 1)
	// ══════════════════════════════════════

	// ── Clear / Cloudy ──
	10001: {"🌙", "Clear"},
	11001: {"🌙", "Mostly Clear"},
	11011: {"🌙☁️", "Partly Cloudy"},
	11021: {"🌥️", "Mostly Cloudy"},
	10011: {"☁️", "Cloudy"},
	11031: {"🌙", "Partly Cloudy and Mostly Clear"},

	// ── Fog ──
	20001: {"🌫️", "Fog"},
	21001: {"🌫️", "Light Fog"},
	21011: {"🌙🌫️", "Mostly Clear and Light Fog"},
	21021: {"🌙☁️🌫️", "Partly Cloudy and Light Fog"},
	21031: {"🌥️🌫️", "Mostly Cloudy and Light Fog"},
	21061: {"🌙🌫️", "Mostly Clear and Fog"},
	21071: {"🌙☁️🌫️", "Partly Cloudy and Fog"},
	21081: {"🌥️🌫️", "Mostly Cloudy and Fog"},

	// ── Drizzle ──
	40001: {"🌧️", "Drizzle"},
	42031: {"🌙🌧️", "Mostly Clear and Drizzle"},
	42041: {"🌙☁️🌧️", "Partly Cloudy and Drizzle"},
	42051: {"🌥️🌧️", "Mostly Cloudy and Drizzle"},

	// ── Light Rain ──
	42001: {"🌦️", "Light Rain"},
	42131: {"🌙🌦️", "Mostly Clear and Light Rain"},
	42141: {"🌙☁️🌦️", "Partly Cloudy and Light Rain"},
	42151: {"🌥️🌦️", "Mostly Cloudy and Light Rain"},

	// ── Rain ──
	40011: {"🌧️", "Rain"},
	42081: {"🌙☁️🌧️", "Partly Cloudy and Rain"},
	42091: {"🌙🌧️", "Mostly Clear and Rain"},
	42101: {"🌥️🌧️", "Mostly Cloudy and Rain"},

	// ── Heavy Rain ──
	42011: {"🌧️", "Heavy Rain"},
	42021: {"🌙☁️🌧️", "Partly Cloudy and Heavy Rain"},
	42111: {"🌙🌧️", "Mostly Clear and Heavy Rain"},
	42121: {"🌥️🌧️", "Mostly Cloudy and Heavy Rain"},

	// ── Flurries ──
	50011: {"🌨️", "Flurries"},
	51151: {"🌙🌨️", "Mostly Clear and Flurries"},
	51161: {"🌙☁️🌨️", "Partly Cloudy and Flurries"},
	51171: {"🌥️🌨️", "Mostly Cloudy and Flurries"},

	// ── Light Snow ──
	51001: {"🌨️", "Light Snow"},
	51021: {"🌙🌨️", "Mostly Clear and Light Snow"},
	51031: {"🌙☁️🌨️", "Partly Cloudy and Light Snow"},
	51041: {"🌥️🌨️", "Mostly Cloudy and Light Snow"},
	51221: {"🌧️🌨️", "Drizzle and Light Snow"},

	// ── Snow ──
	50001: {"🌨️", "Snow"},
	51051: {"🌙🌨️", "Mostly Clear and Snow"},
	51061: {"🌙☁️🌨️", "Partly Cloudy and Snow"},
	51071: {"🌥️🌨️", "Mostly Cloudy and Snow"},

	// ── Heavy Snow ──
	51011: {"❄️", "Heavy Snow"},
	51191: {"🌙❄️", "Mostly Clear and Heavy Snow"},
	51201: {"🌙☁️❄️", "Partly Cloudy and Heavy Snow"},
	51211: {"🌥️❄️", "Mostly Cloudy and Heavy Snow"},

	// ── Mixed Snow ──
	51081: {"🌧️🌨️", "Rain and Snow"},
	51101: {"🌧️🌨️", "Drizzle and Snow"},
	51121: {"🌨️🧊", "Snow and Ice Pellets"},
	51141: {"🌨️🧊", "Snow and Freezing Rain"},

	// ── Freezing Drizzle ──
	60001: {"🧊", "Freezing Drizzle"},
	60021: {"🌙☁️🧊", "Partly Cloudy and Freezing Drizzle"},
	60031: {"🌙🧊", "Mostly Clear and Freezing Drizzle"},
	60041: {"🌥️🧊", "Mostly Cloudy and Freezing Drizzle"},
	62041: {"🌧️🧊", "Drizzle and Freezing Drizzle"},
	62061: {"🌦️🧊", "Light Rain and Freezing Drizzle"},

	// ── Light Freezing Rain ──
	62001: {"🧊", "Light Freezing Rain"},
	62031: {"🌙☁️🧊", "Partly Cloudy and Light Freezing Rain"},
	62051: {"🌙🧊", "Mostly Clear and Light Freezing Rain"},
	62091: {"🌥️🧊", "Mostly Cloudy and Light Freezing Rain"},

	// ── Freezing Rain ──
	60011: {"🧊", "Freezing Rain"},
	62121: {"🌧️🧊", "Drizzle and Freezing Rain"},
	62131: {"🌙🧊", "Mostly Clear and Freezing Rain"},
	62141: {"🌙☁️🧊", "Partly Cloudy and Freezing Rain"},
	62151: {"🌥️🧊", "Mostly Cloudy and Freezing Rain"},
	62201: {"🌦️🧊", "Light Rain and Freezing Rain"},
	62221: {"🌧️🧊", "Rain and Freezing Rain"},

	// ── Heavy Freezing Rain ──
	62011: {"🧊", "Heavy Freezing Rain"},
	62021: {"🌙☁️🧊", "Partly Cloudy and Heavy Freezing Rain"},
	62071: {"🌙🧊", "Mostly Clear and Heavy Freezing Rain"},
	62081: {"🌥️🧊", "Mostly Cloudy and Heavy Freezing Rain"},

	// ── Light Ice Pellets ──
	71021: {"🧊", "Light Ice Pellets"},
	71101: {"🌙🧊", "Mostly Clear and Light Ice Pellets"},
	71111: {"🌙☁️🧊", "Partly Cloudy and Light Ice Pellets"},
	71121: {"🌥️🧊", "Mostly Cloudy and Light Ice Pellets"},

	// ── Ice Pellets ──
	70001: {"🧊", "Ice Pellets"},
	71051: {"🌧️🧊", "Drizzle and Ice Pellets"},
	71061: {"🧊🧊", "Freezing Rain and Ice Pellets"},
	71071: {"🌙☁️🧊", "Partly Cloudy and Ice Pellets"},
	71081: {"🌙🧊", "Mostly Clear and Ice Pellets"},
	71091: {"🌥️🧊", "Mostly Cloudy and Ice Pellets"},
	71151: {"🌦️🧊", "Light Rain and Ice Pellets"},
	71171: {"🌧️🧊", "Rain and Ice Pellets"},

	// ── Heavy Ice Pellets ──
	71011: {"🧊", "Heavy Ice Pellets"},
	71031: {"🧊🧊", "Freezing Rain and Heavy Ice Pellets"},
	71131: {"🌙🧊", "Mostly Clear and Heavy Ice Pellets"},
	71141: {"🌙☁️🧊", "Partly Cloudy and Heavy Ice Pellets"},
	71161: {"🌥️🧊", "Mostly Cloudy and Heavy Ice Pellets"},

	// ── Thunderstorm ──
	80001: {"⛈️", "Thunderstorm"},
	80011: {"🌙⛈️", "Mostly Clear and Thunderstorm"},
	80021: {"🌥️⛈️", "Mostly Cloudy and Thunderstorm"},
	80031: {"🌙☁️⛈️", "Partly Cloudy and Thunderstorm"},
}

func weatherInfo(code int) (string, string) {
	if entry, ok := weatherCodes[code]; ok {
		return entry.icon, entry.desc
	}
	return "❓", "Unknown"
}

func windDirectionLabel(deg float64) string {
	dirs := []string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}
	idx := int((deg + 22.5) / 45.0) % 8
	return dirs[idx]
}

func main() {
	godotenv.Load()
	key := os.Getenv("TOMORROW_KEY")
	if len(os.Args) < 2 {
		fmt.Println("usage: go run main.go <location> [units]")
		os.Exit(1)
	}
	location := os.Args[1]
	units := "metric"
	waybar := false
	for i := 2; i < len(os.Args); i++ {
		switch os.Args[i] {
		case "--waybar":
			waybar = true
		default:
			units = os.Args[i]
		}
	}

	url := "https://api.tomorrow.io/v4/weather/realtime?location=" + location + "&units=" + units + "&apikey=" + key
	resp, err := http.Get(url)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var w weatherResponse
	if err := json.Unmarshal(body, &w); err != nil {
		fmt.Fprintln(os.Stderr, "failed to parse response:", err)
		os.Exit(1)
	}

	v := w.Data.Values

	// Prefer most specific weather code: night > day > fullDay > basic
	code := v.WeatherCode
	if v.WeatherCodeFullDay != nil {
		code = *v.WeatherCodeFullDay
	}
	if v.WeatherCodeDay != nil {
		code = *v.WeatherCodeDay
	}
	if v.WeatherCodeNight != nil {
		code = *v.WeatherCodeNight
	}
	icon, desc := weatherInfo(code)

	tempUnit := "°C"
	speedUnit := "km/h"
	visUnit := "km"
	if units == "imperial" {
		tempUnit = "°F"
		speedUnit = "mph"
		visUnit = "mi"
	}

	temp := fmt.Sprintf("%.0f%s", v.Temperature, tempUnit)
	feelsLike := fmt.Sprintf("%.0f%s", v.TemperatureApparent, tempUnit)
	humidity := fmt.Sprintf("%.0f%%", v.Humidity)
	wind := fmt.Sprintf("%.0f %s %s", v.WindSpeed, speedUnit, windDirectionLabel(v.WindDirection))
	visibility := fmt.Sprintf("%.1f %s", v.Visibility, visUnit)
	cloudCover := fmt.Sprintf("%.0f%%", v.CloudCover)
	precipProb := fmt.Sprintf("%.0f%%", v.PrecipitationProb)

	if waybar {
		tooltip := fmt.Sprintf("%s  %s\n%s\n\nTemp  %s\nHumidity  %s\nWind  %s\nPrecip  %s\nUV  %.0f\nVisibility  %s\nClouds  %s",
			icon, desc, w.Location.Name,
			temp, humidity, wind, precipProb, v.UvIndex, visibility, cloudCover)

		out := map[string]any{
			"text":    fmt.Sprintf("%s %s", icon, feelsLike),
			"tooltip": tooltip,
			"class":   desc,
		}
		j, _ := json.Marshal(out)
		fmt.Println(string(j))
	} else {
		out := map[string]any{
			"location":    w.Location.Name,
			"icon":        icon,
			"description": desc,
			"temperature": temp,
			"feels_like":  feelsLike,
			"humidity":    humidity,
			"wind":        wind,
			"uv_index":    v.UvIndex,
			"visibility":  visibility,
			"cloud_cover": cloudCover,
			"precip_prob": precipProb,
		}
		j, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(j))
	}
}
