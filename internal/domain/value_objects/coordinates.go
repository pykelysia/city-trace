// Package value_objects 值对象定义
// 不可变、无身份标识的领域对象，如坐标、文件信息等。
package value_objects

import (
	"fmt"
	"math"
)

// Coordinates 地理坐标值对象，提供距离计算和方向角等地理工具方法
type Coordinates struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

func NewCoordinates(lat, lng float64) *Coordinates {
	return &Coordinates{Lat: lat, Lng: lng}
}

// IsValid 校验坐标范围
func (c *Coordinates) IsValid() bool {
	return c.Lat >= -90 && c.Lat <= 90 && c.Lng >= -180 && c.Lng <= 180
}

func (c *Coordinates) String() string {
	return fmt.Sprintf("%.6f,%.6f", c.Lat, c.Lng)
}

// DistanceTo 使用 Haversine 公式计算到目标点的球面距离（米）
func (c *Coordinates) DistanceTo(other *Coordinates) float64 {
	if other == nil {
		return -1
	}
	const earthRadius = 6371000
	lat1 := c.Lat * math.Pi / 180
	lng1 := c.Lng * math.Pi / 180
	lat2 := other.Lat * math.Pi / 180
	lng2 := other.Lng * math.Pi / 180
	dLat := lat2 - lat1
	dLng := lng2 - lng1
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	return earthRadius * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

// BearingTo 计算到目标点的方向角（度，0-360）
func (c *Coordinates) BearingTo(other *Coordinates) float64 {
	if other == nil {
		return 0
	}
	lat1 := c.Lat * math.Pi / 180
	lat2 := other.Lat * math.Pi / 180
	dLng := (other.Lng - c.Lng) * math.Pi / 180
	y := math.Sin(dLng) * math.Cos(lat2)
	x := math.Cos(lat1)*math.Sin(lat2) - math.Sin(lat1)*math.Cos(lat2)*math.Cos(dLng)
	bearing := math.Atan2(y, x) * 180 / math.Pi
	if bearing < 0 {
		bearing += 360
	}
	return bearing
}

// IsNearby 判断目标点是否在指定半径（米）内
func (c *Coordinates) IsNearby(other *Coordinates, maxDistanceMeters float64) bool {
	distance := c.DistanceTo(other)
	return distance >= 0 && distance <= maxDistanceMeters
}
