package mysqlclient

import (
	"os"
	"testing"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm/logger"
)

const testDSNEnv = "MYSQLCLIENT_TEST_DSN"

// MySQLTestConf returns the MySQL given by MYSQLCLIENT_TEST_DSN, e.g. "root:root@tcp(127.0.0.1:3306)/test",
// or skips the test. The tests write to and delete from that database, so never point it at a shared one.
func MySQLTestConf(t *testing.T) *DatabaseConf {
	t.Helper()
	dsn := os.Getenv(testDSNEnv)
	if dsn == "" {
		t.Skipf("needs MySQL: set %s", testDSNEnv)
	}
	conf, err := mysqldriver.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	return &DatabaseConf{Host: conf.Addr, User: conf.User, Password: conf.Passwd, Database: conf.DBName, LogLevel: logger.Info}
}
