package runner

import (
	"context"
	"time"

	"github.com/yongPhone/agentbench/core"
)

// ============================================================================
// Middleware 接口和类型定义
// ============================================================================

// Middleware 定义中间件接口
type Middleware[Input, Output any] interface {
	// Process 处理 Agent 调用
	Process(ctx context.Context, input Input, next core.AgentFunc[Input, Output]) (Output, error)
}

// MiddlewareFunc 函数类型的中间件
type MiddlewareFunc[Input, Output any] func(ctx context.Context, input Input, next core.AgentFunc[Input, Output]) (Output, error)

// Process 实现 Middleware 接口
func (f MiddlewareFunc[Input, Output]) Process(ctx context.Context, input Input, next core.AgentFunc[Input, Output]) (Output, error) {
	return f(ctx, input, next)
}

// ============================================================================
// 中间件链
// ============================================================================

// MiddlewareChain 中间件链
type MiddlewareChain[Input, Output any] struct {
	middlewares []Middleware[Input, Output]
}

// NewMiddlewareChain 创建新的中间件链
func NewMiddlewareChain[Input, Output any]() *MiddlewareChain[Input, Output] {
	return &MiddlewareChain[Input, Output]{
		middlewares: make([]Middleware[Input, Output], 0),
	}
}

// Use 添加中间件
func (mc *MiddlewareChain[Input, Output]) Use(middleware Middleware[Input, Output]) {
	mc.middlewares = append(mc.middlewares, middleware)
}

// Execute 执行中间件链
func (mc *MiddlewareChain[Input, Output]) Execute(ctx context.Context, input Input, agent core.AgentFunc[Input, Output]) (Output, error) {
	if len(mc.middlewares) == 0 {
		return agent(ctx, input)
	}

	// 构建中间件调用链
	handler := agent
	for i := len(mc.middlewares) - 1; i >= 0; i-- {
		middleware := mc.middlewares[i]
		next := handler
		handler = func(ctx context.Context, input Input) (Output, error) {
			return middleware.Process(ctx, input, next)
		}
	}

	return handler(ctx, input)
}

// ============================================================================
// 内置中间件
// ============================================================================

// LoggingMiddleware 日志中间件
type LoggingMiddleware[Input, Output any] struct {
	Logger func(level string, format string, args ...interface{})
}

func (m *LoggingMiddleware[Input, Output]) Process(ctx context.Context, input Input, next core.AgentFunc[Input, Output]) (Output, error) {
	m.Logger("INFO", "Agent call started with input: %v", input)
	start := time.Now()

	output, err := next(ctx, input)

	duration := time.Since(start)
	if err != nil {
		m.Logger("ERROR", "Agent call failed after %v: %v", duration, err)
	} else {
		m.Logger("INFO", "Agent call succeeded in %v", duration)
	}

	return output, err
}

// RetryMiddleware 重试中间件
type RetryMiddleware[Input, Output any] struct {
	MaxAttempts int
	Delay       time.Duration
	ShouldRetry func(error) bool
}

func (m *RetryMiddleware[Input, Output]) Process(ctx context.Context, input Input, next core.AgentFunc[Input, Output]) (Output, error) {
	var output Output
	var err error

	for attempt := 0; attempt < m.MaxAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return output, ctx.Err()
			case <-time.After(m.Delay):
			}
		}

		output, err = next(ctx, input)
		if err == nil {
			return output, nil
		}

		if m.ShouldRetry != nil && !m.ShouldRetry(err) {
			return output, err
		}
	}

	return output, err
}

// TimeoutMiddleware 超时中间件
type TimeoutMiddleware[Input, Output any] struct {
	Timeout time.Duration
}

func (m *TimeoutMiddleware[Input, Output]) Process(ctx context.Context, input Input, next core.AgentFunc[Input, Output]) (Output, error) {
	ctx, cancel := context.WithTimeout(ctx, m.Timeout)
	defer cancel()

	return next(ctx, input)
}

// MetricsMiddleware 指标收集中间件
type MetricsMiddleware[Input, Output any] struct {
	OnComplete func(duration time.Duration, err error)
}

func (m *MetricsMiddleware[Input, Output]) Process(ctx context.Context, input Input, next core.AgentFunc[Input, Output]) (Output, error) {
	start := time.Now()
	output, err := next(ctx, input)
	duration := time.Since(start)

	if m.OnComplete != nil {
		m.OnComplete(duration, err)
	}

	return output, err
}

