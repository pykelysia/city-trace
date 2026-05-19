package service

import (
	"context"
)

// --- DTOs ---

// WeatherInfo 天气信息（对齐 OpenAPI Weather schema）
type WeatherInfo struct {
	Temp      float64 `json:"temp"`
	Humidity  float64 `json:"humidity"`
	WindSpeed float64 `json:"windSpeed"`
	WindDir   string  `json:"windDir"`
	Condition string  `json:"condition"`
	Icon      string  `json:"icon"`
}

// WeatherResponse Context 天气接口的完整响应
type WeatherResponse struct {
	Location string      `json:"location"`
	Weather  WeatherInfo `json:"weather"`
}

// WeatherService 天气查询服务接口
type WeatherService interface {
	// GetWeather 根据经纬度查询天气
	GetWeather(ctx context.Context, lat, lon float64) (*WeatherInfo, error)
	// GetWeatherByCity 根据城市名称查询天气
	GetWeatherByCity(ctx context.Context, city string) (*WeatherInfo, error)
}
