// Package weather OpenWeather API 客户端
//
// 基于 OpenWeather One Call API 3.0 / Current Weather Data。
// 限流 1 req/s，burst 5。
package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"city-trace/internal/service"
	"city-trace/pkg/config"

	"golang.org/x/time/rate"
)

// windDirections 16 方位风向映射
var windDirections = []string{
	"N", "NNE", "NE", "ENE",
	"E", "ESE", "SE", "SSE",
	"S", "SSW", "SW", "WSW",
	"W", "WNW", "NW", "NNW",
}

// Client OpenWeather API 客户端
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	limiter    *rate.Limiter
}

// NewClient 创建 OpenWeather 客户端
func NewClient(cfg *config.WeatherConfig) *Client {
	return &Client{
		apiKey:  cfg.APIKey,
		baseURL: cfg.BaseURL,
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		},
		limiter: rate.NewLimiter(rate.Limit(1), 5),
	}
}

// owCurrentResponse OpenWeather Current Weather API 响应
type owCurrentResponse struct {
	Coord      owCoord     `json:"coord"`
	Weather    []owWeather `json:"weather"`
	Main       owMain      `json:"main"`
	Wind       owWind      `json:"wind"`
	Name       string      `json:"name"`
	Cod        int         `json:"cod"`
	Message    string      `json:"message,omitempty"`
}

type owCoord struct {
	Lon float64 `json:"lon"`
	Lat float64 `json:"lat"`
}

type owWeather struct {
	ID          int    `json:"id"`
	Main        string `json:"main"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

type owMain struct {
	Temp     float64 `json:"temp"`
	Humidity float64 `json:"humidity"`
}

type owWind struct {
	Speed float64 `json:"speed"`
	Deg   float64 `json:"deg"`
}

// getWeather 通用天气查询
func (c *Client) getWeather(ctx context.Context, params url.Values) (*service.WeatherInfo, error) {
	params.Set("appid", c.apiKey)
	params.Set("units", "metric")
	params.Set("lang", "zh_cn")

	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limited: %w", err)
	}

	u, _ := url.Parse(c.baseURL + "/weather")
	u.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http do: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var owResp owCurrentResponse
	if err := json.Unmarshal(body, &owResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if owResp.Cod != 200 {
		return nil, fmt.Errorf("openweather error (code %d): %s", owResp.Cod, owResp.Message)
	}

	cond := ""
	icon := ""
	if len(owResp.Weather) > 0 {
		cond = owResp.Weather[0].Description
		icon = owResp.Weather[0].Icon
	}

	return &service.WeatherInfo{
		Temp:      owResp.Main.Temp,
		Humidity:  float64(owResp.Main.Humidity),
		WindSpeed: owResp.Wind.Speed,
		WindDir:   degreesToDirection(owResp.Wind.Deg),
		Condition: cond,
		Icon:      fmt.Sprintf("https://openweathermap.org/img/wn/%s@2x.png", icon),
	}, nil
}

// GetWeather 根据经纬度查询天气
func (c *Client) GetWeather(ctx context.Context, lat, lon float64) (*service.WeatherInfo, error) {
	params := url.Values{}
	params.Set("lat", fmt.Sprintf("%.4f", lat))
	params.Set("lon", fmt.Sprintf("%.4f", lon))
	return c.getWeather(ctx, params)
}

// GetWeatherByCity 根据城市名称查询天气
func (c *Client) GetWeatherByCity(ctx context.Context, city string) (*service.WeatherInfo, error) {
	params := url.Values{}
	params.Set("q", city)
	return c.getWeather(ctx, params)
}

// degreesToDirection 将风向度数转为 16 方位文字
func degreesToDirection(deg float64) string {
	index := int((deg + 11.25) / 22.5) % 16
	if index < 0 {
		index = 0
	}
	return windDirections[index]
}
