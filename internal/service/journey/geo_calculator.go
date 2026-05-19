// Package journey 轨迹处理与地理计算服务
package journey

import (
	"math"
	"sort"
	"time"

	"city-trace/internal/domain/models"
)

// GeoCalculatorConfig 地理计算器配置
type GeoCalculatorConfig struct {
	StopDetectionMinDuration     time.Duration
	StopDetectionMaxRadiusMeters float64
}

// GeoCalculator 地理计算器，提供距离、方位角、停留检测等地理计算功能
type GeoCalculator struct {
	config *GeoCalculatorConfig
}

// NewGeoCalculator 创建地理计算器，config 为 nil 时使用默认配置
func NewGeoCalculator(config *GeoCalculatorConfig) *GeoCalculator {
	if config == nil {
		config = &GeoCalculatorConfig{
			StopDetectionMinDuration:     5 * time.Minute,
			StopDetectionMaxRadiusMeters: 50.0,
		}
	}
	return &GeoCalculator{config: config}
}

// earthRadius 地球平均半径（米）
const earthRadius = 6371000.0

// degToRad 角度转弧度
func degToRad(deg float64) float64 {
	return deg * math.Pi / 180
}

// HaversineDistance 计算两点之间的距离（米）
func (c *GeoCalculator) HaversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	dLat := degToRad(lat2 - lat1)
	dLon := degToRad(lon2 - lon1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(degToRad(lat1))*math.Cos(degToRad(lat2))*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	return earthRadius * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

// distanceBetween 计算两个轨迹点之间的距离（米）
func (c *GeoCalculator) distanceBetween(p1, p2 *models.TrajectoryPoint) float64 {
	return c.HaversineDistance(p1.Latitude, p1.Longitude, p2.Latitude, p2.Longitude)
}

// CalculateBearing 计算方位角（度，0-360）
func (c *GeoCalculator) CalculateBearing(lat1, lon1, lat2, lon2 float64) float64 {
	dLon := degToRad(lon2 - lon1)
	y := math.Sin(dLon) * math.Cos(degToRad(lat2))
	x := math.Cos(degToRad(lat1))*math.Sin(degToRad(lat2)) -
		math.Sin(degToRad(lat1))*math.Cos(degToRad(lat2))*math.Cos(dLon)
	bearing := math.Atan2(y, x) * 180 / math.Pi
	if bearing < 0 {
		bearing += 360
	}
	return bearing
}

// IsStopPoint 检测指定范围内的点集是否为停留点
func (c *GeoCalculator) IsStopPoint(points []models.TrajectoryPoint) bool {
	if len(points) < 2 {
		return false
	}

	start := points[0]
	end := points[len(points)-1]
	duration := end.Timestamp.Sub(start.Timestamp)

	if duration < c.config.StopDetectionMinDuration {
		return false
	}

	// 检查所有点的最大半径
	centerLat, centerLon := c.calculateCentroid(points)
	maxDist := 0.0
	for _, p := range points {
		dist := c.HaversineDistance(centerLat, centerLon, p.Latitude, p.Longitude)
		if dist > maxDist {
			maxDist = dist
		}
	}

	return maxDist <= c.config.StopDetectionMaxRadiusMeters
}

// calculateCentroid 计算点集质心
func (c *GeoCalculator) calculateCentroid(points []models.TrajectoryPoint) (lat, lon float64) {
	if len(points) == 0 {
		return 0, 0
	}
	var totalLat, totalLon float64
	for _, p := range points {
		totalLat += p.Latitude
		totalLon += p.Longitude
	}
	n := float64(len(points))
	return totalLat / n, totalLon / n
}

// CalculateDistance 计算轨迹点序列的总距离（米）
func (c *GeoCalculator) CalculateDistance(points []models.TrajectoryPoint) float64 {
	if len(points) < 2 {
		return 0
	}
	total := 0.0
	for i := 1; i < len(points); i++ {
		total += c.distanceBetween(&points[i-1], &points[i])
	}
	return total
}

// SimplifyDouglasPeucker DP轨迹简化算法
func (c *GeoCalculator) SimplifyDouglasPeucker(points []models.TrajectoryPoint, epsilon float64) []models.TrajectoryPoint {
	if len(points) < 3 {
		return points
	}

	// 找到距离起点-终点线段最远的点
	maxDist := 0.0
	maxIdx := 0

	for i := 1; i < len(points)-1; i++ {
		dist := c.pointToLineDistance(&points[i], &points[0], &points[len(points)-1])
		if dist > maxDist {
			maxDist = dist
			maxIdx = i
		}
	}

	// 如果最大距离小于阈值，返回起点和终点
	if maxDist < epsilon {
		return []models.TrajectoryPoint{points[0], points[len(points)-1]}
	}

	// 递归处理左右两段
	left := c.SimplifyDouglasPeucker(points[:maxIdx+1], epsilon)
	right := c.SimplifyDouglasPeucker(points[maxIdx:], epsilon)

	// 合并结果（去掉重复的中间点）
	return append(left[:len(left)-1], right...)
}

// pointToLineDistance 计算点到线段的距离（米）
func (c *GeoCalculator) pointToLineDistance(point, lineStart, lineEnd *models.TrajectoryPoint) float64 {
	a := c.distanceBetween(lineStart, point)
	b := c.distanceBetween(point, lineEnd)
	cl := c.distanceBetween(lineStart, lineEnd)

	if cl == 0 {
		return a
	}

	// 使用海伦公式计算点到线段的距离
	s := (a + b + cl) / 2
	area := math.Sqrt(s * (s - a) * (s - b) * (s - cl))
	return 2 * area / cl
}

// CalculateTrajectoryStats 计算完整轨迹统计信息
func (c *GeoCalculator) CalculateTrajectoryStats(points []models.TrajectoryPoint) *models.TrajectoryStats {
	stats := &models.TrajectoryStats{TotalPoints: len(points)}
	if len(points) < 2 {
		return stats
	}

	var totalDist float64
	var maxSpeed float64
	speeds := make([]float64, 0, len(points))

	for i := 1; i < len(points); i++ {
		dist := c.distanceBetween(&points[i-1], &points[i])
		totalDist += dist

		dur := points[i].Timestamp.Sub(points[i-1].Timestamp).Seconds()
		if dur > 0 && points[i].Speed != nil {
			speedKmh := *points[i].Speed * 3.6
			speeds = append(speeds, speedKmh)
			if speedKmh > maxSpeed {
				maxSpeed = speedKmh
			}
		}
	}

	stats.TotalDistance = totalDist / 1000 // 转换为 km
	stats.MaxSpeed = maxSpeed

	totalDur := points[len(points)-1].Timestamp.Sub(points[0].Timestamp)
	stats.TotalDuration = totalDur.Seconds()

	if totalDur.Hours() > 0 {
		stats.AvgSpeed = stats.TotalDistance / totalDur.Hours()
	}

	if len(speeds) > 0 {
		sort.Float64s(speeds)
		mid := len(speeds) / 2
		if len(speeds)%2 == 0 {
			stats.AvgSpeed = (speeds[mid-1] + speeds[mid]) / 2
		} else {
			stats.AvgSpeed = speeds[mid]
		}
	}

	return stats
}
