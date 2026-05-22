// Package ai AI 后端（Python 服务）gRPC 客户端
//
// 接口与请求/响应结构对齐 proto/generated/citytrace.proto：
//
//	ProcessImage         ↔ ImageRequest / ImageResponse
//	ProcessAudio         ↔ AudioRequest / AudioResponse
//	GenerateStory        ↔ StoryRequest / StoryResponse
//	GenerateStoryStream  ↔ StoryRequest / stream StoryStreamResponse
//	SummarizeTrip        ↔ TripSummarizeRequest / TripSummarizeResponse
//	AnalyzeProfile       ↔ ProfileRequest / ProfileResponse
package ai

import (
	"context"
	"fmt"
	"math"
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
	ImageURL     string
	LocationName string
}

// ProcessImageResponse 图片分析响应 → ImageResponse{description, refined_tags[], ocr_content}
type ProcessImageResponse struct {
	Description string
	RefinedTags []string
	OCRContent  string
}

// ProcessAudioRequest 音频分析请求 → AudioRequest{audio_url}
type ProcessAudioRequest struct {
	AudioURL string
}

// ProcessAudioResponse 音频分析响应 → AudioResponse{transcript, sentiment, keywords[]}
type ProcessAudioResponse struct {
	Transcript string
	Sentiment  string
	Keywords   []string
}

// StoryMoment 游记素材瞬间 → Moment{type, timestamp, location_name, content_text, image_url, image_desc}
type StoryMoment struct {
	Type         string
	Timestamp    string
	LocationName string
	ContentText  string
	ImageURL     string
	ImageDesc    string
}

// GenerateStoryRequest 游记生成请求 → StoryRequest{moments[], style, custom_prompt}
type GenerateStoryRequest struct {
	Moments      []StoryMoment
	Style        string
	CustomPrompt string
}

// GenerateStoryResponse 游记生成响应 → StoryResponse{title, body, hashtags[]}
type GenerateStoryResponse struct {
	Title    string
	Body     string
	Hashtags []string
}

// TripSummarizeRequest 行程总结请求 → TripSummarizeRequest{moments[]}
type TripSummarizeRequest struct {
	Moments []StoryMoment
}

// TripSummarizeResponse 行程总结响应 → TripSummarizeResponse{summary}
type TripSummarizeResponse struct {
	Summary string
}

// ProfileRequest 行程档案评价请求 → ProfileRequest{trip_summaries[]}
type ProfileRequest struct {
	TripSummaries []string
}

// ProfileResponse 行程档案评价响应 → ProfileResponse{evaluation, tags[]}
type ProfileResponse struct {
	Evaluation string
	Tags       []string
}

// BackendStatus AI 后端服务状态
type BackendStatus struct {
	Status     string
	Version    string
	Uptime     string
	QueueDepth int
}

// BackendModel AI 模型信息
type BackendModel struct {
	ID          string
	Name        string
	Description string
	IsAvailable bool
}

// StoryStreamChunk 流式游记生成的单个数据块
type StoryStreamChunk struct {
	Type      pb.StoryChunkType // BODY_TOKEN / METADATA / COMPLETE
	Title     string            // METADATA / COMPLETE 时填充
	BodyToken string            // BODY_TOKEN 时的单 token
	Body      string            // COMPLETE 时的完整正文
	Hashtags  []string          // METADATA / COMPLETE 时填充
	Err       error             // 流式传输中的错误
}

// AIBackendClient AI 后端客户端接口
// 方法名与 proto CityTraceAI service RPC 保持一致。
type AIBackendClient interface {
	ProcessImage(ctx context.Context, req *ProcessImageRequest) (*ProcessImageResponse, error)
	ProcessAudio(ctx context.Context, req *ProcessAudioRequest) (*ProcessAudioResponse, error)
	GenerateStory(ctx context.Context, req *GenerateStoryRequest) (*GenerateStoryResponse, error)
	GenerateStoryStream(ctx context.Context, req *GenerateStoryRequest) (<-chan *StoryStreamChunk, error)
	SummarizeTrip(ctx context.Context, req *TripSummarizeRequest) (*TripSummarizeResponse, error)
	AnalyzeProfile(ctx context.Context, req *ProfileRequest) (*ProfileResponse, error)
	GetStatus(ctx context.Context) (*BackendStatus, error)
	GetModels(ctx context.Context) ([]BackendModel, error)
	Close() error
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

func (f *fallbackClient) GenerateStoryStream(_ context.Context, _ *GenerateStoryRequest) (<-chan *StoryStreamChunk, error) {
	ch := make(chan *StoryStreamChunk, 1)
	ch <- &StoryStreamChunk{Err: fmt.Errorf("AI service unavailable")}
	close(ch)
	return ch, nil
}

func (f *fallbackClient) SummarizeTrip(_ context.Context, _ *TripSummarizeRequest) (*TripSummarizeResponse, error) {
	return nil, fmt.Errorf("AI service unavailable")
}

func (f *fallbackClient) AnalyzeProfile(_ context.Context, _ *ProfileRequest) (*ProfileResponse, error) {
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

// NewAIBackendClient 根据配置创建 AI 后端客户端（gRPC）
// endpoint 为空时返回降级客户端。
func NewAIBackendClient(cfg *config.AIConfig) AIBackendClient {
	if cfg.Endpoint == "" {
		return NewFallbackClient()
	}
	return NewGRPCClient(cfg)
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
	pbMoments := buildPBMoments(req.Moments)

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

func (g *grpcClient) GenerateStoryStream(ctx context.Context, req *GenerateStoryRequest) (<-chan *StoryStreamChunk, error) {
	pbMoments := buildPBMoments(req.Moments)

	stream, err := g.client.GenerateStoryStream(ctx, &pb.StoryRequest{
		Moments:      pbMoments,
		Style:        req.Style,
		CustomPrompt: req.CustomPrompt,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc generate story stream: %w", err)
	}

	ch := make(chan *StoryStreamChunk, 8)
	go func() {
		defer close(ch)
		for {
			pbChunk, err := stream.Recv()
			if err != nil {
				ch <- &StoryStreamChunk{Err: err}
				return
			}
			ch <- &StoryStreamChunk{
				Type:      pbChunk.ChunkType,
				Title:     cleanAIResponse(pbChunk.Title),
				BodyToken: pbChunk.BodyToken,
				Body:      cleanAIResponse(pbChunk.Body),
				Hashtags:  pbChunk.Hashtags,
			}
		}
	}()
	return ch, nil
}

func (g *grpcClient) SummarizeTrip(ctx context.Context, req *TripSummarizeRequest) (*TripSummarizeResponse, error) {
	pbMoments := buildPBMoments(req.Moments)

	pbResp, err := g.client.SummarizeTrip(ctx, &pb.TripSummarizeRequest{
		Moments: pbMoments,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc summarize trip: %w", err)
	}

	return &TripSummarizeResponse{
		Summary: pbResp.Summary,
	}, nil
}

func (g *grpcClient) AnalyzeProfile(ctx context.Context, req *ProfileRequest) (*ProfileResponse, error) {
	pbResp, err := g.client.AnalyzeProfile(ctx, &pb.ProfileRequest{
		TripSummaries: req.TripSummaries,
	})
	if err != nil {
		return nil, fmt.Errorf("grpc analyze profile: %w", err)
	}

	return &ProfileResponse{
		Evaluation: pbResp.Evaluation,
		Tags:       pbResp.Tags,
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

func (m *mockClient) GenerateStoryStream(ctx context.Context, _ *GenerateStoryRequest) (<-chan *StoryStreamChunk, error) {
	ch := make(chan *StoryStreamChunk, 8)
	go func() {
		defer close(ch)
		defer func() { recover() }()

		// METADATA
		select {
		case <-ctx.Done():
			return
		case <-time.After(500 * time.Millisecond):
		}
		ch <- &StoryStreamChunk{
			Type:     pb.StoryChunkType_METADATA,
			Title:    "城市漫步记",
			Hashtags: []string{"城市探索", "漫步", "旅行日记"},
		}

		// BODY_TOKENs
		tokens := []string{"这", "是", "一段", "美好", "的", "城市", "探索", "之旅", "。", "从清晨", "到黄昏", "，", "我们", "穿行", "在", "陌生", "而", "熟悉", "的", "街道", "上..."}
		for _, token := range tokens {
			select {
			case <-ctx.Done():
				return
			case <-time.After(80 * time.Millisecond):
			}
			ch <- &StoryStreamChunk{
				Type:      pb.StoryChunkType_BODY_TOKEN,
				BodyToken: token,
			}
		}

		// COMPLETE
		select {
		case <-ctx.Done():
			return
		case <-time.After(200 * time.Millisecond):
		}
		ch <- &StoryStreamChunk{
			Type:     pb.StoryChunkType_COMPLETE,
			Title:    "城市漫步记",
			Body:     "这是一段美好的城市探索之旅。从清晨到黄昏，我们穿行在陌生而熟悉的街道上...",
			Hashtags: []string{"城市探索", "漫步", "旅行日记"},
		}
	}()
	return ch, nil
}

func (m *mockClient) SummarizeTrip(ctx context.Context, _ *TripSummarizeRequest) (*TripSummarizeResponse, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(2000 * time.Millisecond):
	}

	return &TripSummarizeResponse{
		Summary: "这次行程途径多个城市地标，以步行和地铁为主要交通方式，天气整体晴好，情绪积极。",
	}, nil
}

func (m *mockClient) AnalyzeProfile(ctx context.Context, _ *ProfileRequest) (*ProfileResponse, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(1500 * time.Millisecond):
	}

	return &ProfileResponse{
		Evaluation: "你是一个热爱城市探索的旅行者，偏好文化景点和美食体验，行程节奏适中。",
		Tags:       []string{"城市探索", "文化爱好者", "美食达人", "节奏适中"},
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

// --- 工具函数 ---

// buildPBMoments 将 StoryMoment 切片转换为 proto Moment 切片
func buildPBMoments(moments []StoryMoment) []*pb.Moment {
	pbMoments := make([]*pb.Moment, len(moments))
	for i, m := range moments {
		pbMoments[i] = &pb.Moment{
			Type:         m.Type,
			Timestamp:    m.Timestamp,
			LocationName: m.LocationName,
			ContentText:  m.ContentText,
			ImageUrl:     m.ImageURL,
			ImageDesc:    m.ImageDesc,
		}
	}
	return pbMoments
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

	text = strings.ReplaceAll(text, "\\u003c", "<")
	text = strings.ReplaceAll(text, "\\u003e", ">")
	text = strings.ReplaceAll(text, "\\u0026", "&")

	text = strings.ReplaceAll(text, `,"`, "\n\n")
	text = strings.ReplaceAll(text, `",`, "\n\n")

	re4 := regexp.MustCompile(`\n{3,}`)
	text = re4.ReplaceAllString(text, "\n\n")

	text = strings.TrimSpace(text)

	return text
}
