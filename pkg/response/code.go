// Package response 统一响应
// 定义全量业务状态码和标准 JSON 响应结构，handler 层通过此包向前端返回 {code, msg, data}。
package response

// 业务状态码（0 表示成功，1xxx 系统级，2xxx 认证，3xxx 业务资源，5xxx AI 服务）
const (
	CodeSuccess           = 0
	ErrInternal           = 1001 // 服务器内部错误
	ErrInvalidParams      = 1002 // 参数 / 文件格式或大小错误
	ErrDatabase           = 1003 // 数据库内部错误
	ErrThirdParty         = 1004 // 第三方服务错误
	ErrNotLoggedIn        = 2001 // 用户未登录 / Header 缺失
	ErrTokenInvalid       = 2002 // Token 无效或已过期
	ErrAccountPassword    = 2003 // 账号或密码错误
	ErrAccountExists      = 2004 // 账户已注册
	ErrUserNotFound       = 2005 // 用户不存在
	ErrPermissionDenied   = 2006 // 无权操作他人数据
	ErrJourneyNotFound    = 3001 // 行程不存在
	ErrMomentNotFound     = 3002 // 瞬间不存在
	ErrFolderNotFound     = 3003 // 文件夹不存在
	ErrJourneyOngoing     = 3004 // 已有进行中的行程
	ErrJourneyEnded       = 3005 // 行程已结束
	ErrFileUpload         = 3006 // 文件处理/上传失败
	ErrStoryNotFound      = 3007 // 游记不存在
	ErrTrajectoryNotFound = 3008 // 轨迹不存在
	ErrGeoLocation        = 3051 // 地理/POI 信息获取失败
	ErrNoWeather          = 3052 // 天气查询无结果
	ErrAITimeout          = 5001 // AI 响应超时
	ErrAIUnavailable      = 5002 // AI 服务不可用
	ErrGenerationFailed   = 5003 // 游记生成失败
	ErrContentPolicy      = 5004 // 内容触发风控/违规
	ErrAnalyzeFailed      = 5005 // 图像/音频分析失败
	ErrTypeError          = 5006 // 输入类型不匹配
)

var codeMessages = map[int]string{
	CodeSuccess:           "Success.",
	ErrInternal:           "服务器内部错误。",
	ErrInvalidParams:      "参数错误 / 文件格式或大小错误。",
	ErrDatabase:           "数据库内部错误。",
	ErrThirdParty:         "第三方服务错误。",
	ErrNotLoggedIn:        "用户未登录 / Header缺失。",
	ErrTokenInvalid:       "Token 无效或已过期。",
	ErrAccountPassword:    "账号或密码错误。",
	ErrAccountExists:      "账户已注册。",
	ErrUserNotFound:       "用户不存在。",
	ErrPermissionDenied:   "无权操作他人数据。",
	ErrJourneyNotFound:    "行程不存在。",
	ErrMomentNotFound:     "瞬间不存在。",
	ErrFolderNotFound:     "文件夹不存在。",
	ErrJourneyOngoing:     "已有进行中的行程。",
	ErrJourneyEnded:       "行程已结束。",
	ErrFileUpload:         "文件处理/上传失败。",
	ErrStoryNotFound:      "游记不存在。",
	ErrTrajectoryNotFound: "轨迹不存在。",
	ErrGeoLocation:        "地理/POI 信息获取失败。",
	ErrNoWeather:          "天气查询无结果。",
	ErrAITimeout:          "AI 响应超时。",
	ErrAIUnavailable:      "AI 服务不可用。",
	ErrGenerationFailed:   "游记生成失败。",
	ErrContentPolicy:      "内容触发风控/违规。",
	ErrAnalyzeFailed:      "图像/音频分析失败。",
	ErrTypeError:          "输入类型不匹配。",
}

// GetMessage 根据业务状态码获取中文错误描述
func GetMessage(code int) string {
	if msg, ok := codeMessages[code]; ok {
		return msg
	}
	return "未知错误。"
}
