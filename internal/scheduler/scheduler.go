package scheduler

import (
	"context"
	"sync"

	"github.com/HelloAnner/net-doctor/internal/config"
	"github.com/HelloAnner/net-doctor/internal/probes"
	"github.com/rs/zerolog"
)

// Scheduler 探针调度器
type Scheduler struct {
	logger *zerolog.Logger
	wg     sync.WaitGroup
}

// NewScheduler 创建新的调度器
func NewScheduler(logger *zerolog.Logger) *Scheduler {
	return &Scheduler{
		logger: logger,
	}
}

// Start 启动所有探针
func (s *Scheduler) Start(ctx context.Context, cfg *config.Config) error {
	s.logger.Info().Int("total_probes", len(cfg.Probes)).Msg("开始启动探针")
	
	for _, probeConfig := range cfg.Probes {
		if !probeConfig.Enabled {
			s.logger.Info().
				Str("probe", probeConfig.Name).
				Msg("跳过已禁用的探针")
			continue
		}
		
		// 创建探针实例
		prober, err := probes.NewProber(probeConfig)
		if err != nil {
			s.logger.Error().
				Err(err).
				Str("probe", probeConfig.Name).
				Msg("创建探针失败")
			continue
		}
		
		// 查找目标
		var target config.Target
		if probeConfig.Type != "dns_resolve" {
			t, err := cfg.FindTarget(probeConfig.Target)
			if err != nil {
				s.logger.Error().
					Err(err).
					Str("probe", probeConfig.Name).
					Str("target", probeConfig.Target).
					Msg("查找目标失败")
				continue
			}
			target = *t
		} else {
			// DNS探针使用特殊的目标格式
			target = config.Target{
				Name:    probeConfig.TargetHost,
				Address: probeConfig.TargetHost,
			}
		}
		
		// 启动探针
		s.wg.Add(1)
		go s.runProbe(ctx, prober, probeConfig, target)
	}
	
	return nil
}

// runProbe 运行单个探针
func (s *Scheduler) runProbe(ctx context.Context, prober probes.Prober, probeConfig config.ProbeConfig, target config.Target) {
	defer s.wg.Done()
	
	probeLogger := s.logger.With().
		Str("probe_name", probeConfig.Name).
		Str("probe_type", probeConfig.Type).
		Logger()
	
	probeLogger.Info().
		Str("target", target.Address).
		Msg("启动探针")
	
	// 运行探针
	if err := prober.Run(ctx, probeLogger, target); err != nil {
		probeLogger.Error().
			Err(err).
			Msg("探针运行失败")
	}
	
	probeLogger.Info().Msg("探针运行结束")
}

// Wait 等待所有探针完成
func (s *Scheduler) Wait() {
	s.wg.Wait()
}

// Stop 停止所有探针
func (s *Scheduler) Stop() {
	s.logger.Info().Msg("正在停止所有探针...")
	// 通过context取消来实现停止
}