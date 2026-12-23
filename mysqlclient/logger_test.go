package mysqlclient

import (
	"context"
	"testing"
	"time"

	"gitlab.matrixport.com/base/errors"
	"gitlab.matrixport.com/common/log"
	"gorm.io/gorm/logger"
)

func Test_Trace(t *testing.T) {
	t.Parallel()
	log.InitLogger("beat", true, "DEBUG", "json", log.OnlyOutputStdout)
	l := NewLogger(logger.Config{
		SlowThreshold:             time.Millisecond * 100,
		Colorful:                  false,
		IgnoreRecordNotFoundError: true,
		LogLevel:                  logger.Info,
	})
	l.Trace(context.Background(), time.Now(), func() (sql string, rowsAffected int64) {
		return "select * from test", 1
	}, errors.NotValidf("test error"))
}
