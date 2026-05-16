package models

// Hotspot 地理热点模型，用于附近推荐和分类浏览
type Hotspot struct {
	ID              string   `json:"id" db:"id"`
	Name            string   `json:"name" db:"name"`
	Description     string   `json:"description,omitempty" db:"description"`
	Lat             float64  `json:"lat" db:"lat"`
	Lon             float64  `json:"lon" db:"lon"`
	Category        string   `json:"category" db:"category"`
	PopularityScore float64  `json:"popularityScore" db:"popularity_score"`
	Rating          float64  `json:"rating,omitempty" db:"rating"`
	Tags            []string `json:"tags,omitempty" db:"tags"`
}

// HotspotCategory 热点分类
type HotspotCategory struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// GeoStats 地理统计概览
type GeoStats struct {
	TotalHotspots  int     `json:"totalHotspots"`
	TotalCities    int     `json:"totalCities"`
	AvgRating      float64 `json:"avgRating"`
	MostPopular    string  `json:"mostPopular"`
}
