// Package ai AI 后端（Python 服务）客户端
//
// 接口与响应/请求结构对齐 proto/generated/citytrace.proto：
//   ProcessImage  ↔ ImageRequest / ImageResponse
//   ProcessAudio  ↔ AudioRequest / AudioResponse
//   GenerateStory ↔ StoryRequest / StoryResponse
//
// 当前实现为 HTTP 轮询模式。当 protoc + gRPC 工具链就绪后，
// 可通过 proto 生成的 gRPC stub 实现 AIBackendClient 接口即可无缝替换。
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	"city-trace/pkg/config"
	pb "city-trace/proto/generated"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// --- 后端请求/响应结构（对齐 proto） ---

// ProcessImageRequest 图片分析请求 → ImageRequest{image_url, location_name}
type ProcessImageRequest struct {
	ImageURL     string `json:"image_url"`
	LocationName string `json:"location_name"`
}

// ProcessImageResponse 图片分析响应 → ImageResponse{description, refined_tags[], ocr_content}
type ProcessImageResponse struct {
	Description string   `json:"description"`
	RefinedTags []string `json:"refined_tags"`
	OCRContent  string   `json:"ocr_content"`
}

// ProcessAudioRequest 音频分析请求 → AudioRequest{audio_url}
type ProcessAudioRequest struct {
	AudioURL string `json:"audio_url"`
}

// ProcessAudioResponse 音频分析响应 → AudioResponse{transcript, sentiment, keywords[]}
type ProcessAudioResponse struct {
	Transcript string   `json:"transcript"`
	Sentiment  string   `json:"sentiment"`
	Keywords   []string `json:"keywords"`
}

// StoryMoment 游记素材瞬间 → Moment{type, timestamp, location_name, content_text, image_url, image_desc}
type StoryMoment struct {
	Type         string `json:"type"`
	Timestamp    string `json:"timestamp"`
	LocationName string `json:"location_name"`
	ContentText  string `json:"content_text"`
	ImageURL     string `json:"image_url"`
	ImageDesc    string `json:"image_desc"`
}

// GenerateStoryRequest 游记生成请求 → StoryRequest{moments[], style, custom_prompt}
type GenerateStoryRequest struct {
	Moments      []StoryMoment `json:"moments"`
	Style        string        `json:"style"`
	CustomPrompt string        `json:"custom_prompt,omitempty"`
}

// GenerateStoryResponse 游记生成响应 → StoryResponse{title, body, hashtags[]}
type GenerateStoryResponse struct {
	Title    string   `json:"title"`
	Body     string   `json:"body"`
	Hashtags []string `json:"hashtags"`
}

// BackendStatus AI 后端服务状态
type BackendStatus struct {
	Status     string `json:"status"`
	Version    string `json:"version"`
	Uptime     string `json:"uptime"`
	QueueDepth int    `json:"queueDepth"`
}

// BackendModel AI 模型信息
type BackendModel struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsAvailable bool   `json:"isAvailable"`
}

// AIBackendClient AI 后端客户端接口
// 方法名与 proto CityTraceAI service RPC 保持一致。
type AIBackendClient interface {
	ProcessImage(ctx context.Context, req *ProcessImageRequest) (*ProcessImageResponse, error)
	ProcessAudio(ctx context.Context, req *ProcessAudioRequest) (*ProcessAudioResponse, error)
	GenerateStory(ctx context.Context, req *GenerateStoryRequest) (*GenerateStoryResponse, error)
	GetStatus(ctx context.Context) (*BackendStatus, error)
	GetModels(ctx context.Context) ([]BackendModel, error)
	Close() error
}

// httpClient 基于 HTTP 的 AI 后端客户端（生产环境应替换为 gRPC）
type httpClient struct {
	baseURL    string
	authToken  string
	httpClient *http.Client
	maxRetries int
}

// NewHTTPClient 创建 HTTP 模式的 AI 后端客户端
func NewHTTPClient(cfg *config.AIConfig) AIBackendClient {
	transport := &http.Transport{
		MaxIdleConns:        10,
		MaxIdleConnsPerHost: 5,
		IdleConnTimeout:     90 * time.Second,
	}

	return &httpClient{
		baseURL:    cfg.Endpoint,
		authToken:  cfg.AuthToken,
		maxRetries: cfg.MaxRetries,
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   time.Duration(cfg.TimeoutSeconds) * time.Second,
		},
	}
}

// doWithRetry 带指数退避重试的 HTTP POST 请求
func (c *httpClient) doWithRetry(ctx context.Context, path string, reqBody, respBody interface{}) error {
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(attempt*attempt*5) * time.Second
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		body, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}

		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("create request: %w", err)
		}
		httpReq.Header.Set("Content-Type", "application/json")
		if c.authToken != "" {
			httpReq.Header.Set("Authorization", "Bearer "+c.authToken)
		}

		resp, err := c.httpClient.Do(httpReq)
		if err != nil {
			lastErr = fmt.Errorf("http do: %w", err)
			continue
		}

		respBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("read response: %w", err)
			continue
		}

		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("ai backend status %d: %s", resp.StatusCode, string(respBytes))
			continue
		}

		if resp.StatusCode >= 400 {
			return fmt.Errorf("ai backend status %d: %s", resp.StatusCode, string(respBytes))
		}

		if err := json.Unmarshal(respBytes, respBody); err != nil {
			return fmt.Errorf("unmarshal response: %w", err)
		}
		return nil
	}

	return fmt.Errorf("max retries exceeded: %w", lastErr)
}

func (c *httpClient) Close() error {
	c.httpClient.CloseIdleConnections()
	return nil
}

func (c *httpClient) ProcessImage(ctx context.Context, req *ProcessImageRequest) (*ProcessImageResponse, error) {
	var resp ProcessImageResponse
	if err := c.doWithRetry(ctx, "/v1/analyze/image", req, &resp); err != nil {
		return nil, err
	}
	cleanTags(&resp.RefinedTags)
	return &resp, nil
}

func (c *httpClient) ProcessAudio(ctx context.Context, req *ProcessAudioRequest) (*ProcessAudioResponse, error) {
	var resp ProcessAudioResponse
	if err := c.doWithRetry(ctx, "/v1/analyze/audio", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *httpClient) GenerateStory(ctx context.Context, req *GenerateStoryRequest) (*GenerateStoryResponse, error) {
	var resp GenerateStoryResponse
	if err := c.doWithRetry(ctx, "/v1/generate/story", req, &resp); err != nil {
		return nil, err
	}
	cleanTags(&resp.Hashtags)
	return &resp, nil
}

func (c *httpClient) GetStatus(ctx context.Context) (*BackendStatus, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/v1/status", nil)
	if err != nil {
		return nil, fmt.Errorf("create status request: %w", err)
	}
	if c.authToken != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.authToken)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("get status: %w", err)
	}
	defer resp.Body.Close()

	var status BackendStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, fmt.Errorf("decode status: %w", err)
	}
	return &status, nil
}

func (c *httpClient) GetModels(ctx context.Context) ([]BackendModel, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/v1/models", nil)
	if err != nil {
		return nil, fmt.Errorf("create models request: %w", err)
	}
	if c.authToken != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.authToken)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("get models: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Models []BackendModel `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode models: %w", err)
	}
	return result.Models, nil
}

// cleanTags 清理 AI 返回的标签：去除空串、trim 空格、去重
func cleanTags(tags *[]string) {
	if tags == nil {
		return
	}
	seen := make(map[string]struct{}, len(*tags))
	cleaned := make([]string, 0, len(*tags))
	for _, t := range *tags {
		if t == "" {
			continue
		}
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		cleaned = append(cleaned, t)
	}
	*tags = cleaned
}

// --- 降级客户端：AI 后端不可用时返回兜底数据 ---

// fallbackClient AI 后端不可用时的降级客户端
type fallbackClient struct{}

func NewFallbackClient() AIBackendClient {
	return &fallbackClient{}
}

func (f *fallbackClient) ProcessImage(_ context.Context, _ *ProcessImageRequest) (*ProcessImageResponse, error) {
	return &ProcessImageResponse{
		Description: "AI backend unavailable.",
		RefinedTags: []string{},
	}, nil
}

func (f *fallbackClient) ProcessAudio(_ context.Context, _ *ProcessAudioRequest) (*ProcessAudioResponse, error) {
	return &ProcessAudioResponse{
		Transcript: "AI backend unavailable.",
		Sentiment:  "neutral",
		Keywords:   []string{},
	}, nil
}

func (f *fallbackClient) GenerateStory(_ context.Context, _ *GenerateStoryRequest) (*GenerateStoryResponse, error) {
	return nil, fmt.Errorf("AI service unavailable")
}

func (f *fallbackClient) GetStatus(_ context.Context) (*BackendStatus, error) {
	return &BackendStatus{
		Status:  "unavailable",
		Version: "unknown",
	}, nil
}

func (f *fallbackClient) Close() error {
	return nil
}

func (f *fallbackClient) GetModels(_ context.Context) ([]BackendModel, error) {
	return []BackendModel{}, nil
}

// NewAIBackendClient 根据配置创建 AI 后端客户端
// protocol=grpc 时使用 gRPC 客户端，否则使用 HTTP；endpoint 为空时返回降级客户端。
func NewAIBackendClient(cfg *config.AIConfig) AIBackendClient {
	if cfg.Endpoint == "" {
		return NewFallbackClient()
	}
	if cfg.Protocol == "grpc" {
		return NewGRPCClient(cfg)
	}
	return NewHTTPClient(cfg)
}

// --- gRPC 客户端（对齐 proto CityTraceAI service）---

// grpcClient 基于 proto 生成的 CityTraceAIClient，实现 AIBackendClient 接口。
type grpcClient struct {
	client pb.CityTraceAIClient
	conn   *grpc.ClientConn
}

// authInterceptor 创建 gRPC 认证拦截器，向每个请求注入认证令牌
func authInterceptor(token string) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		md := metadata.Pairs(
			"authorization", token,
			"Authorization", token,
			"auth-token", token,
			"x-auth-token", token,
		)
		ctx = metadata.NewOutgoingContext(ctx, md)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// NewGRPCClient 创建 gRPC 模式的 AI 后端客户端
func NewGRPCClient(cfg *config.AIConfig) AIBackendClient {
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	if cfg.AuthToken != "" {
		opts = append(opts, grpc.WithUnaryInterceptor(authInterceptor(cfg.AuthToken)))
	}

	conn, err := grpc.NewClient(cfg.Endpoint, opts...)
	if err != nil {
		return NewFallbackClient()
	}

	return &grpcClient{
		client: pb.NewCityTraceAIClient(conn),
		conn:   conn,
	}
}

func (g *grpcClient) ProcessImage(ctx context.Context, req *ProcessImageRequest) (*ProcessImageResponse, error) {
	pbResp, err := g.client.ProcessImage(ctx, &pb.ImageRequest{
		ImageUrl:     req.ImageURL,
		LocationName: req.LocationName,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc process image: %w", err)
	}

	return &ProcessImageResponse{
		Description: pbResp.Description,
		RefinedTags: pbResp.RefinedTags,
		OCRContent:  pbResp.OcrContent,
	}, nil
}

func (g *grpcClient) ProcessAudio(ctx context.Context, req *ProcessAudioRequest) (*ProcessAudioResponse, error) {
	pbResp, err := g.client.ProcessAudio(ctx, &pb.AudioRequest{
		AudioUrl: req.AudioURL,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc process audio: %w", err)
	}

	return &ProcessAudioResponse{
		Transcript: pbResp.Transcript,
		Sentiment:  pbResp.Sentiment,
		Keywords:   pbResp.Keywords,
	}, nil
}

func (g *grpcClient) GenerateStory(ctx context.Context, req *GenerateStoryRequest) (*GenerateStoryResponse, error) {
	pbMoments := make([]*pb.Moment, len(req.Moments))
	for i, m := range req.Moments {
		pbMoments[i] = &pb.Moment{
			Type:         m.Type,
			Timestamp:    m.Timestamp,
			LocationName: m.LocationName,
			ContentText:  m.ContentText,
			ImageUrl:     m.ImageURL,
			ImageDesc:    m.ImageDesc,
		}
	}

	pbResp, err := g.client.GenerateStory(ctx, &pb.StoryRequest{
		Moments:      pbMoments,
		Style:        req.Style,
		CustomPrompt: req.CustomPrompt,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc generate story: %w", err)
	}

	return &GenerateStoryResponse{
		Title:    cleanAIResponse(pbResp.Title),
		Body:     cleanAIResponse(pbResp.Body),
		Hashtags: pbResp.Hashtags,
	}, nil
}

func (g *grpcClient) Close() error {
	if g.conn != nil {
		return g.conn.Close()
	}
	return nil
}

func (g *grpcClient) GetStatus(_ context.Context) (*BackendStatus, error) {
	return &BackendStatus{
		Status:  "available",
		Version: "gRPC",
	}, nil
}

func (g *grpcClient) GetModels(_ context.Context) ([]BackendModel, error) {
	return []BackendModel{
		{ID: "grpc", Name: "gRPC Backend", Description: "Connected via gRPC", IsAvailable: true},
	}, nil
}

// --- 模拟客户端（开发 / 演示用） ---

// mockClient 模拟 AI 后端响应（开发环境用）
type mockClient struct{}

func NewMockClient() AIBackendClient {
	return &mockClient{}
}

func (m *mockClient) ProcessImage(ctx context.Context, _ *ProcessImageRequest) (*ProcessImageResponse, error) {
	latency := time.Duration(math.Max(float64(time.Now().UnixNano()%3000), 500)) * time.Millisecond
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(latency):
	}

	return &ProcessImageResponse{
		Description: "图片内容：城市街道，有人在散步，天气晴朗。",
		RefinedTags: []string{"城市", "街道", "散步", "晴天"},
		OCRContent:  "",
	}, nil
}

func (m *mockClient) ProcessAudio(ctx context.Context, _ *ProcessAudioRequest) (*ProcessAudioResponse, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(1500 * time.Millisecond):
	}

	return &ProcessAudioResponse{
		Transcript: "今天天气真好，我们在这里散步感觉很舒服。",
		Sentiment:  "positive",
		Keywords:   []string{"散步", "天气", "舒适"},
	}, nil
}

func (m *mockClient) GenerateStory(ctx context.Context, _ *GenerateStoryRequest) (*GenerateStoryResponse, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(3000 * time.Millisecond):
	}

	return &GenerateStoryResponse{
		Title:    "城市漫步记",
		Body:     "这是一段美好的城市探索之旅。从清晨到黄昏，我们穿行在陌生而熟悉的街道上...",
		Hashtags: []string{"城市探索", "漫步", "旅行日记"},
	}, nil
}

func (m *mockClient) GetStatus(_ context.Context) (*BackendStatus, error) {
	return &BackendStatus{
		Status:     "available",
		Version:    "1.0.0 (mock)",
		Uptime:     "72h",
		QueueDepth: 0,
	}, nil
}

func (m *mockClient) Close() error {
	return nil
}

func (m *mockClient) GetModels(_ context.Context) ([]BackendModel, error) {
	return []BackendModel{
		{ID: "gpt-4o", Name: "GPT-4o", Description: "多模态模型，支持图像理解和文本生成", IsAvailable: true},
		{ID: "whisper-1", Name: "Whisper", Description: "语音转文字模型", IsAvailable: true},
		{ID: "claude-3", Name: "Claude 3", Description: "文本生成模型，用于游记创作", IsAvailable: false},
	}, nil
}

// cleanAIResponse 清理 AI 返回的数据，处理转义字符和分隔符
func cleanAIResponse(text string) string {
	if text == "" {
		return text
	}

	text = strings.ReplaceAll(text, `\\n`, "\n")
	text = strings.ReplaceAll(text, `\"`, `"`)

	re1 := regexp.MustCompile(`",">+`)
	text = re1.ReplaceAllString(text, "\n\n")

	re2 := regexp.MustCompile(`">+`)
	text = re2.ReplaceAllString(text, "\n\n")

	re3 := regexp.MustCompile(`>{2,}`)
	text = re3.ReplaceAllString(text, "\n\n")

	text = strings.ReplaceAll(text, `\u003c`, "<")
	text = strings.ReplaceAll(text, `\u003e`, ">")
	text = strings.ReplaceAll(text, `\u0026`, "&")

	text = strings.ReplaceAll(text, `,"`, "\n\n")
	text = strings.ReplaceAll(text, `",`, "\n\n")

	re4 := regexp.MustCompile(`\n{3,}`)
	text = re4.ReplaceAllString(text, "\n\n")

	text = strings.TrimSpace(text)

	return text
}
