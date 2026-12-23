package mysqlclient

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gitlab.matrixport.com/common/log"
	"go.uber.org/zap"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/utils"
)

const (
	commonStr = "%s "
)

type mcLogImpl struct {
	logger.Config
}

func NewLogger(config logger.Config) logger.Interface {
	return &mcLogImpl{
		Config: config,
	}
}

func (m *mcLogImpl) LogMode(logLevel logger.LogLevel) logger.Interface {
	l := *m
	l.Config.LogLevel = logLevel
	return &l
}

func (m *mcLogImpl) Info(ctx context.Context, msg string, args ...interface{}) {
	if m.Config.LogLevel >= logger.Info {
		// found that gorm library contains \n in msg, which is not expected in structured logging
		msg = strings.ReplaceAll(msg, "\n", "")
		msg := fmt.Sprintf(commonStr+msg, append([]interface{}{utils.FileWithLineNum()}, args...)...)
		log.InfoZ(ctx, msg)
	}
}

func (m *mcLogImpl) Warn(ctx context.Context, msg string, args ...interface{}) {
	if m.Config.LogLevel >= logger.Warn {
		msg = strings.ReplaceAll(msg, "\n", "")
		msg := fmt.Sprintf(commonStr+msg, append([]interface{}{utils.FileWithLineNum()}, args...)...)
		log.WarnZ(ctx, msg)
	}
}

func (m *mcLogImpl) Error(ctx context.Context, msg string, args ...interface{}) {
	if m.Config.LogLevel >= logger.Error {
		// found that gorm library contains \n in msg, which is not expected in structured logging
		msg = strings.ReplaceAll(msg, "\n", "")
		msg = fmt.Sprintf(commonStr+msg, append([]interface{}{utils.FileWithLineNum()}, args...)...)
		log.ErrorZ(ctx, msg)
	}
}

func (m *mcLogImpl) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	if m.Config.LogLevel <= logger.Silent {
		return
	}
	elapsed := time.Since(begin)
	switch {
	case err != nil && m.Config.LogLevel >= logger.Error:
		sql, rows := fc()
		// Don't do log.Error(alert) in this common library; application layer should handle error logging instead.
		log.WarnZ(ctx, "exec sql failed", zap.Error(err), zap.String("sql", sql), zap.Int64("rows", rows),
			zap.String("sql_used_path", utils.FileWithLineNum()), zap.Duration("elapsed", elapsed))
	case elapsed > m.SlowThreshold && m.SlowThreshold != 0 && m.Config.LogLevel >= logger.Warn:
		sql, rows := fc()
		slowLog := fmt.Sprintf("SLOW SQL >= %v", m.SlowThreshold)
		log.WarnZ(ctx, "exec sql slow", zap.Error(err), zap.Duration("elapsed", elapsed), zap.String("sql", sql),
			zap.String("slow_log", slowLog), zap.Duration("slow_threshold", m.SlowThreshold), zap.Int64("rows", rows),
			zap.String("sql_used_path", utils.FileWithLineNum()))
	case m.Config.LogLevel == logger.Info:
		sql, rows := fc()
		log.DebugZ(ctx, "exec sql debug info", zap.String("sql", sql), zap.Int64("rows", rows), zap.String("sql_used_path", utils.FileWithLineNum()),
			zap.Duration("elapsed", elapsed))
	}
}
