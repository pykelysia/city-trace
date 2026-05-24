// Package idgen 提供统一的业务 ID 生成函数。
// 格式: {prefix}_{timestamp_ms}_{random}
package idgen

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"
)

// NewID 生成带前缀的业务主键，格式: {prefix}_{timestamp_ms}_{random}
func NewID(prefix string) string {
	return NewIDWithRand(prefix, 10000)
}

// NewIDWithRand 生成指定随机数上界的业务主键
func NewIDWithRand(prefix string, maxRand int64) string {
	n, err := rand.Int(rand.Reader, big.NewInt(maxRand))
	if err != nil {
		// fallback：极端情况下 crypto/rand 失败，使用纳秒后几位
		n = big.NewInt(time.Now().UnixNano() % maxRand)
	}
	return fmt.Sprintf("%s_%d_%d", prefix, time.Now().UnixMilli(), n.Int64())
}
