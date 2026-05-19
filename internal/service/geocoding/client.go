// Package geocoding 高德地图 API 客户端
//
// 实现地理编码、逆地理编码、路径规划和地点搜索。
// 使用 golang.org/x/time/rate 做客户端限流，默认 3 req/s，burst 5。
package geocoding

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"city-trace/internal/service"
	"city-trace/pkg/config"

	"golang.org/x/time/rate"
)

// Client 高德地图 API 客户端
type Client struct {
	apiKey    string
	baseURL   string
	httpClient *http.Client
	limiter   *rate.Limiter
}

// NewClient 创建高德地图客户端
func NewClient(cfg *config.GeocodingConfig) *Client {
	return &Client{
		apiKey:  cfg.APIKey,
		baseURL: cfg.BaseURL,
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		},
		limiter: rate.NewLimiter(rate.Limit(3), 5),
	}
}



// amapGeocode 高德地理编码结果项
type amapGeocode struct {
	FormattedAddress string `json:"formatted_address"`
	Province         string `json:"province"`
	City             string `json:"city"`
	District         string `json:"district"`
	Township         string `json:"township"`
	AdCode           string `json:"adcode"`
	Country          string `json:"country"`
	Level            string `json:"level"`
	Location         string `json:"location"` // "lng,lat"
}

// amapRegeocode 高德逆地理编码结果
type amapRegeocode struct {
	FormattedAddress string            `json:"formatted_address"`
	AddressComponent amapAddressComp   `json:"addressComponent"`
	Aois             []amapAoi         `json:"aois,omitempty"`
}

type amapAddressComp struct {
	Country       string         `json:"country"`
	Province      string         `json:"province"`
	City          string         `json:"city"`
	District      string         `json:"district"`
	Township      string         `json:"township"`
	AdCode        string         `json:"adcode"`
	Neighborhood  amapSubInfo    `json:"neighborhood"`
	StreetNumber  amapSubInfo    `json:"streetNumber"`
	Building      amapSubInfo    `json:"building"`
}

type amapSubInfo struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type amapAoi struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	AdCode   string `json:"adcode"`
	Location string `json:"location"`
	Area     string `json:"area"`
	Distance string `json:"distance"`
	Type     string `json:"type"`
}

// amapDirection 高德驾车路径规划
type amapDirection struct {
	Origin      string           `json:"origin"`
	Destination string           `json:"destination"`
	Paths       []amapPath       `json:"paths"`
}

type amapPath struct {
	Distance  string        `json:"distance"`
	Duration  string        `json:"duration"`
	Toll      string        `json:"toll"`
	Strategy  string        `json:"strategy"`
	Steps     []amapStep    `json:"steps"`
}

type amapStep struct {
	Instruction    string `json:"instruction"`
	Orientation    string `json:"orientation"`
	Road           string `json:"road"`
	Distance       string `json:"distance"`
	Duration       string `json:"duration"`
	Action         string `json:"action"`
	AssistantAction string `json:"assistant_action"`
	Toll           string `json:"toll"`
	TollDistance   string `json:"toll_distance"`
	TollRoad       string `json:"toll_road"`
	Polyline       string `json:"polyline"`
}

// amapPlace 高德地点搜索 POI
type amapPlace struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Address     string `json:"address"`
	Type        string `json:"type"`
	Typecode    string `json:"typecode"`
	Location    string `json:"location"`
	Tel         string `json:"tel,omitempty"`
	Distance    string `json:"distance,omitempty"`
	Rating      string `json:"rating,omitempty"`
	AdCode      string `json:"adcode"`
	Province    string `json:"province"`
	City        string `json:"city"`
	District    string `json:"district"`
}



// parseLocation "lng,lat" → GeoCoordinate
func parseLocation(loc string) (service.GeoCoordinate, error) {
	parts := split2(loc, ",")
	if len(parts) != 2 {
		return service.GeoCoordinate{}, fmt.Errorf("invalid location: %s", loc)
	}
	return service.GeoCoordinate{Lon: parts[0], Lat: parts[1]}, nil
}

func split2(s, sep string) []string {
	for i := 0; i < len(s); i++ {
		if string(s[i]) == sep {
			return []string{s[:i], s[i+1:]}
		}
	}
	return []string{s}
}

// Geocode 地理编码：地址 → 经纬度
func (c *Client) Geocode(ctx context.Context, address, city string) (*service.GeocodingResult, error) {
	params := url.Values{}
	params.Set("address", address)
	if city != "" {
		params.Set("city", city)
	}

	u, _ := url.Parse(c.baseURL + "/v3/geocode/geo")
	u.RawQuery = params.Encode()

	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limited: %w", err)
	}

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

	var amapResp struct {
		Status   string        `json:"status"`
		Info     string        `json:"info"`
		Count    string        `json:"count"`
		Geocodes []amapGeocode `json:"geocodes"`
	}
	if err := json.Unmarshal(body, &amapResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if amapResp.Status != "1" {
		return nil, fmt.Errorf("amap error: %s", amapResp.Info)
	}
	if len(amapResp.Geocodes) == 0 {
		return nil, fmt.Errorf("no geocoding results")
	}

	g := amapResp.Geocodes[0]
	coord, err := parseLocation(g.Location)
	if err != nil {
		return nil, err
	}

	return &service.GeocodingResult{
		Location: coord,
		Address:  g.FormattedAddress,
		Province: g.Province,
		City:     g.City,
		District: g.District,
		AdCode:   g.AdCode,
		Country:  g.Country,
		Level:    g.Level,
	}, nil
}

// ReverseGeocode 逆地理编码：经纬度 → 地址信息
func (c *Client) ReverseGeocode(ctx context.Context, lat, lon string) (*service.ReverseGeocodingResult, error) {
	params := url.Values{}
	params.Set("location", lon+","+lat)
	params.Set("extensions", "base")

	u, _ := url.Parse(c.baseURL + "/v3/geocode/regeo")
	u.RawQuery = params.Encode()

	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limited: %w", err)
	}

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

	var amapResp struct {
		Status   string         `json:"status"`
		Info     string         `json:"info"`
		Regeocode *amapRegeocode `json:"regeocode"`
	}
	if err := json.Unmarshal(body, &amapResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if amapResp.Status != "1" {
		return nil, fmt.Errorf("amap error: %s", amapResp.Info)
	}
	if amapResp.Regeocode == nil {
		return nil, fmt.Errorf("no reverse geocoding results")
	}

	r := amapResp.Regeocode
	comp := r.AddressComponent
	coord := service.GeoCoordinate{Lat: lat, Lon: lon}

	aoiName := ""
	if len(r.Aois) > 0 {
		aoiName = r.Aois[0].Name
	}

	return &service.ReverseGeocodingResult{
		Address:          comp.StreetNumber.Name,
		FormattedAddress: r.FormattedAddress,
		Province:         comp.Province,
		City:             comp.City,
		District:         comp.District,
		Township:         comp.Township,
		Neighborhood:     comp.Neighborhood.Name,
		Street:           comp.StreetNumber.Name,
		AdCode:           comp.AdCode,
		Country:          comp.Country,
		Location:         coord,
		AoiName:          aoiName,
	}, nil
}

// Direction 驾车路径规划
func (c *Client) Direction(ctx context.Context, origin, destination string) (*service.DirectionResult, error) {
	params := url.Values{}
	params.Set("origin", origin)
	params.Set("destination", destination)
	params.Set("strategy", "0")

	u, _ := url.Parse(c.baseURL + "/v3/direction/driving")

	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limited: %w", err)
	}

	u.RawQuery = params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req = addQuery(req, params)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http do: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var directionResp struct {
		Status string        `json:"status"`
		Info   string        `json:"info"`
		Route  *amapDirection `json:"route"`
	}
	if err := json.Unmarshal(body, &directionResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if directionResp.Status != "1" {
		return nil, fmt.Errorf("amap direction error: %s", directionResp.Info)
	}
	if directionResp.Route == nil || len(directionResp.Route.Paths) == 0 {
		return nil, fmt.Errorf("no route found")
	}

	path := directionResp.Route.Paths[0]
	dist, _ := strconv.ParseFloat(path.Distance, 64)
	dur, _ := strconv.ParseFloat(path.Duration, 64)
	toll, _ := strconv.ParseFloat(path.Toll, 64)

	steps := make([]service.DirectionStep, len(path.Steps))
	for i, s := range path.Steps {
		sd, _ := strconv.ParseFloat(s.Distance, 64)
		sdur, _ := strconv.ParseFloat(s.Duration, 64)
		steps[i] = service.DirectionStep{
			Instruction: s.Instruction,
			Distance:    sd,
			Duration:    sdur,
			Road:        s.Road,
			Orientation: s.Orientation,
			Action:      s.Action,
			Polyline:    s.Polyline,
		}
	}

	var polyline string
	if len(path.Steps) > 0 {
		polyline = path.Steps[0].Polyline
	}

	return &service.DirectionResult{
		TotalDistance: dist,
		TotalDuration: math.Round(dur),
		Steps:         steps,
		Polyline:      polyline,
		Toll:          toll,
	}, nil
}

// CalculateDistance 计算两点间直线距离（Haversine 公式）
func (c *Client) CalculateDistance(ctx context.Context, lat1, lng1, lat2, lng2 float64) (*service.DistanceResult, error) {
	const R = 6371000.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c2 := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	distance := R * c2

	return &service.DistanceResult{
		DistanceMeters: math.Round(distance*100) / 100,
		DistanceKm:     math.Round(distance/10) / 100,
	}, nil
}

// PlaceSearch 地点搜索
func (c *Client) PlaceSearch(ctx context.Context, keywords string, page, size int) (*service.PlaceSearchListResponse, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 25 {
		size = 20
	}

	params := url.Values{}
	params.Set("keywords", keywords)
	params.Set("page", strconv.Itoa(page))
	params.Set("offset", strconv.Itoa(size))

	u, _ := url.Parse(c.baseURL + "/v3/place/text")

	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limited: %w", err)
	}

	u.RawQuery = params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req = addQuery(req, params)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http do: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var placeResp struct {
		Status string      `json:"status"`
		Info   string      `json:"info"`
		Count  string      `json:"count"`
		Pois   []amapPlace `json:"pois"`
	}
	if err := json.Unmarshal(body, &placeResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if placeResp.Status != "1" {
		return nil, fmt.Errorf("amap place search error: %s", placeResp.Info)
	}

	total, _ := strconv.Atoi(placeResp.Count)
	list := make([]service.PlaceSearchResult, len(placeResp.Pois))
	for i, p := range placeResp.Pois {
		coord, _ := parseLocation(p.Location)
		list[i] = service.PlaceSearchResult{
			ID:       p.ID,
			Name:     p.Name,
			Address:  p.Address,
			Location: coord,
			Type:     p.Type,
			Tel:      p.Tel,
			Distance: p.Distance,
			Rating:   p.Rating,
			AdCode:   p.AdCode,
			Province: p.Province,
			City:     p.City,
			District: p.District,
		}
	}

	return &service.PlaceSearchListResponse{
		Total: total,
		Page:  page,
		Size:  size,
		List:  list,
	}, nil
}

// addQuery attaches params to an existing request's URL
func addQuery(req *http.Request, params url.Values) *http.Request {
	q := req.URL.Query()
	for k, vs := range params {
		for _, v := range vs {
			q.Add(k, v)
		}
	}
	req.URL.RawQuery = q.Encode()
	return req
}
