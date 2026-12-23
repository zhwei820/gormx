package mysqlclient

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.matrixport.com/common/log"
	"gorm.io/gorm/logger"
)

type CronTask struct {
	TaskID string
	Cron   string
}

func (c *CronTask) TableName() string {
	return "cron_task"
}

func Test_RangeWithPage(t *testing.T) {
	t.Parallel()
	log.InitLogger("mysqlcient", true, "DEBUG", "json", log.OnlyOutputStdout)
	db := NewMysqlDB(&DatabaseConf{
		Host:     "192.168.98.60:3806",
		User:     "root",
		Password: "EYLFAWnChHulkDCRTet44bJMM",
		Database: "dev_beat",
		LogLevel: logger.Info,
	})
	ops.Delete(db, &CronTask{}, "1 = 1")
	records := []*CronTask{{TaskID: "test1", Cron: "test1"}, {TaskID: "test2", Cron: "test2"}, {TaskID: "test3", Cron: "test3"}}
	ops.Create(db, records)
	pageSizeSlice := []int{100, 2, 1, 0}
	for _, pageSize := range pageSizeSlice {
		var results []*CronTask
		index := 0
		for item := range RangeWithPage(context.Background(), db, pageSize, &[]*CronTask{}, "select task_id, cron from cron_task order by task_id") {
			task, ok := item.(*CronTask)
			assert.True(t, ok)
			results = append(results, task)
			assert.Equal(t, records[index].Cron, task.Cron)
			assert.Equal(t, records[index].TaskID, task.TaskID)
			index++
		}
		assert.Len(t, results, 3)

	}

	// sql invalid
	var results []*CronTask
	for item := range RangeWithPage(context.Background(), db, 100, &[]*CronTask{}, "select task_id, cron from cron_task1 order by task_id") {
		_, ok := item.(*CronTask)
		assert.False(t, ok)
	}
	assert.Empty(t, results)

	// will panic
	for item := range RangeWithPage(context.Background(), db, 100, &CronTask{}, "select task_id, cron from cron_task order by task_id") {
		_, ok := item.(*CronTask)
		assert.False(t, ok)
	}
	assert.Empty(t, results)

	ops.Delete(db, &CronTask{}, "1 = 1")
}
