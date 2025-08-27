package probes

import (
	"context"
	"time"

	"github.com/HelloAnner/net-doctor/internal/config"
	"github.com/rs/zerolog"
)

// Prober 探针接口，定义所有探针的统一行为
type Prober interface {
	// Run 启动探针运行，接受上下文用于优雅关闭
	Run(ctx context.Context, logger zerolog.Logger, target config.Target) error
	
	// GetName 返回探针名称
	GetName() string
	
	// GetType 返回探针类型
	GetType() string
}

// ProbeResult 探针执行结果
type ProbeResult string

const (
	ResultSuccess ProbeResult = "SUCCESS"
	ResultTimeout ProbeResult = "TIMEOUT"
	ResultReset   ProbeResult = "RESET"
	ResultFailed  ProbeResult = "FAILED"
)

// ProbeState 探针状态
type ProbeState string

const (
	StateDialing  ProbeState = "DIALING"
	StateIdling   ProbeState = "IDLING"
	StateProbing  ProbeState = "PROBING"
	StateClosing  ProbeState = "CLOSING"
	StateResolving ProbeState = "RESOLVING"
	StateSending  ProbeState = "SENDING"
	StateReceiving ProbeState = "RECEIVING"
)

// BaseProbe 基础探针结构，包含通用功能
type BaseProbe struct {
	Name string
	Type string
}

func (b *BaseProbe) GetName() string {
	return b.Name
}

func (b *BaseProbe) GetType() string {
	return b.Type
}

// LogProbeEvent 记录探针事件的通用方法
func LogProbeEvent(logger zerolog.Logger, state ProbeState, result ProbeResult, duration time.Duration, err error) {
	event := logger.Info().
		Str("state", string(state)).
		Str("result", string(result)).
		Int64("duration_ms", duration.Milliseconds())
	
	if err != nil {
		event = event.Err(err).Str("error_msg", err.Error())
	}
	
	event.Msg("探针执行事件")
}

// LogProbeStart 记录探针开始执行
func LogProbeStart(logger zerolog.Logger, state ProbeState) {
	logger.Info().
		Str("state", string(state)).
		Msg("探针开始执行")
}

// LogProbeEnd 记录探针执行结束
func LogProbeEnd(logger zerolog.Logger, state ProbeState, result ProbeResult, duration time.Duration, err error) {
	event := logger.Info().
		Str("state", string(state)).
		Str("result", string(result)).
		Int64("duration_ms", duration.Milliseconds())
	
	if err != nil {
		event = event.Err(err).Str("error_msg", err.Error())
	}
	
	event.Msg("探针执行完成")
}