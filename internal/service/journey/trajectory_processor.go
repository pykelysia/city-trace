package journey

import (
	"fmt"
	"math"

	"city-trace/internal/domain/models"
)

// TrajectoryProcessorConfig 轨迹处理器配置
type TrajectoryProcessorConfig struct {
	DouglasPeuckerEpsilon    float64
	KalmanFilterEnabled      bool
	KalmanMaxDeviationMeters float64
	OutlierDetectionEnabled  bool
	MaxAngleDiffDegrees      float64
	MaxSpeedDiffMps          float64
	MaxDistanceRatio         float64
}

// DefaultProcessorConfig 默认处理器配置
var DefaultProcessorConfig = &TrajectoryProcessorConfig{
	DouglasPeuckerEpsilon:    0.0001,
	KalmanFilterEnabled:      true,
	KalmanMaxDeviationMeters: 100,
	OutlierDetectionEnabled:  true,
	MaxAngleDiffDegrees:      120,
	MaxSpeedDiffMps:          50,
	MaxDistanceRatio:         5,
}

// TrajectoryProcessor 轨迹处理器，提供滤波、简化、异常检测功能
type TrajectoryProcessor struct {
	geoCalculator *GeoCalculator
	config        *TrajectoryProcessorConfig
}

// NewTrajectoryProcessor 创建轨迹处理器
func NewTrajectoryProcessor(geoCalculator *GeoCalculator, config *TrajectoryProcessorConfig) *TrajectoryProcessor {
	if config == nil {
		config = DefaultProcessorConfig
	}
	return &TrajectoryProcessor{
		geoCalculator: geoCalculator,
		config:        config,
	}
}

// Process 处理轨迹（滤波 + 简化 + 异常检测）
func (p *TrajectoryProcessor) Process(points []models.TrajectoryPoint) ([]models.TrajectoryPoint, error) {
	if len(points) < 2 {
		return nil, fmt.Errorf("at least 2 points required, got %d", len(points))
	}

	result := points

	// 1. Douglas-Peucker 轨迹简化
	if len(result) > 10 {
		result = p.geoCalculator.SimplifyDouglasPeucker(result, p.config.DouglasPeuckerEpsilon)
	}

	// 2. 卡尔曼滤波平滑
	if p.config.KalmanFilterEnabled && len(result) > 3 {
		result = p.kalmanFilter(result)
	}

	// 3. 离群点检测
	if p.config.OutlierDetectionEnabled {
		result = p.detectOutliers(result)
	}

	return result, nil
}

// kalmanFilter 简化的卡尔曼滤波
func (p *TrajectoryProcessor) kalmanFilter(points []models.TrajectoryPoint) []models.TrajectoryPoint {
	if len(points) < 2 {
		return points
	}

	filtered := make([]models.TrajectoryPoint, len(points))
	filtered[0] = points[0]

	for i := 1; i < len(points); i++ {
		curr := points[i]
		prev := filtered[i-1]

		// 计算预期位置（基于前一点的位置和速度方向）
		timeDiff := curr.Timestamp.Sub(prev.Timestamp).Seconds()

		expectedLat := prev.Latitude
		expectedLon := prev.Longitude
		if prev.Speed != nil && prev.Bearing != nil && timeDiff > 0 {
			speed := *prev.Speed
			bearing := *prev.Bearing
			dist := speed * timeDiff
			expectedLat = prev.Latitude + (dist*math.Cos(bearing*math.Pi/180))/111000
			expectedLon = prev.Longitude + (dist*math.Sin(bearing*math.Pi/180))/(111000*math.Cos(prev.Latitude*math.Pi/180))
		}

		// 如果实际位置偏离预期太远，用预期位置修正
		actualDist := p.geoCalculator.HaversineDistance(
			expectedLat, expectedLon, curr.Latitude, curr.Longitude)
		if actualDist > p.config.KalmanMaxDeviationMeters {
			curr.Latitude = expectedLat
			curr.Longitude = expectedLon
		}

		filtered[i] = curr
	}

	return filtered
}

// detectOutliers 离群点检测与移除
func (p *TrajectoryProcessor) detectOutliers(points []models.TrajectoryPoint) []models.TrajectoryPoint {
	if len(points) < 3 {
		return points
	}

	outlierSet := make(map[int]bool)

	for i := 1; i < len(points)-1; i++ {
		prev := points[i-1]
		curr := points[i]
		next := points[i+1]

		// 方向变化
		bearing1 := p.geoCalculator.CalculateBearing(
			prev.Latitude, prev.Longitude, curr.Latitude, curr.Longitude)
		bearing2 := p.geoCalculator.CalculateBearing(
			curr.Latitude, curr.Longitude, next.Latitude, next.Longitude)
		angleDiff := math.Abs(bearing2 - bearing1)
		if angleDiff > 180 {
			angleDiff = 360 - angleDiff
		}

		// 速度变化
		speedDiff := 0.0
		if curr.Speed != nil && prev.Speed != nil {
			speedDiff = math.Abs(*curr.Speed - *prev.Speed)
		}

		// 距离异常比
		dist1 := p.geoCalculator.HaversineDistance(
			prev.Latitude, prev.Longitude, curr.Latitude, curr.Longitude)
		dist2 := p.geoCalculator.HaversineDistance(
			curr.Latitude, curr.Longitude, next.Latitude, next.Longitude)
		avgDist := (dist1 + dist2) / 2
		distRatio := math.Max(dist1, dist2) / math.Max(avgDist, 0.001)

		if angleDiff > p.config.MaxAngleDiffDegrees ||
			speedDiff > p.config.MaxSpeedDiffMps ||
			distRatio > p.config.MaxDistanceRatio {
			outlierSet[i] = true
		}
	}

	if len(outlierSet) == 0 {
		return points
	}

	filtered := make([]models.TrajectoryPoint, 0, len(points)-len(outlierSet))
	for i, p := range points {
		if !outlierSet[i] {
			filtered = append(filtered, p)
		}
	}
	return filtered
}
