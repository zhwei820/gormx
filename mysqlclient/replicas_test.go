package mysqlclient_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/shopspring/decimal"
	"gitlab.matrixport.com/common/log"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/mysqlclient"
	"gorm.io/plugin/dbresolver"
)

func init() {
	log.InitLogger("gorm_test", true, "DEBUG", "json", log.OnlyOutputStdout)
}

const testDBRoot = "root"

func dbConf() *mysqlclient.DatabaseConf {
	return &mysqlclient.DatabaseConf{
		Host:     "127.0.0.1",
		User:     testDBRoot,
		Password: testDBRoot,
		Database: "test",
		LogLevel: logger.Info,
		Replicas: []*mysqlclient.DatabaseUriItems{
			{
				Host:     "127.0.0.1",
				User:     testDBRoot,
				Password: testDBRoot,
				Database: "test",
			},
		},
	}
}

func NewDB() *gorm.DB {
	return mysqlclient.NewMysqlDB(dbConf())
}

type TestTable struct {
	ID        uint32          `json:"-" gorm:"primaryKey;autoIncrement=true"`
	Amount    decimal.Decimal `json:"amount" gorm:"type:decimal(38,18);not null"`
	IntAmount int64           `json:"int_amount" gorm:"not null"`
}

func TestReadReplicas(t *testing.T) {
	t.Parallel()
	db := NewDB()
	db.Migrator().CreateTable(&TestTable{})
	ctx := context.Background()
	query := gorm.G[TestTable](db).WhereRaw("id > 10000").SelectRaw("max(int_amount) as int_amount")

	row, maxErr := query.Take(ctx)
	fmt.Println(maxErr, row)

	for _, q := range []gorm.Query[TestTable]{
		query.Clauses(dbresolver.Read),
		query.Clauses(dbresolver.Use(mysqlclient.ReplicasTag)),
		query.Clauses(mysqlclient.UseReplicasExpression()),
		gorm.G[TestTable](db.Scopes(mysqlclient.UseReplicasScope)).WhereRaw("id > 10000").SelectRaw("max(int_amount) as int_amount"),
	} {
		rows, err := q.Find(ctx)
		fmt.Println(err, rows)
	}
}

// TestReplicaPoolSettings 验证从库连接池是否应用了 MaxOpenConns 配置
// 本地无从库时，dbConf() 中从库与主库指向同一实例，dbresolver 仍会为其建立独立连接池
func TestReplicaPoolSettings(t *testing.T) {
	t.Parallel()
	conf := dbConf()
	conf.MaxOpenConns = 7 // 特殊值，区别于默认 50 与未设置时的 0
	conf.MaxIdleConns = 3
	db := mysqlclient.NewMysqlDB(conf)

	primary, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if got := primary.Stats().MaxOpenConnections; got != 7 {
		t.Errorf("primary MaxOpenConnections = %d, want 7", got)
	}

	resolver, ok := db.Config.Plugins["gorm:db_resolver"].(*dbresolver.DBResolver)
	if !ok {
		t.Fatal("dbresolver plugin not registered")
	}
	replicaCount := 0
	_ = resolver.Call(func(p gorm.ConnPool) error {
		sqlDB, ok := p.(*sql.DB)
		if !ok {
			t.Errorf("unexpected conn pool type %T", p)
			return nil
		}
		if sqlDB == primary { // 未配置 Sources 时主库也作为 source 被遍历，跳过
			return nil
		}
		replicaCount++
		if got := sqlDB.Stats().MaxOpenConnections; got != 7 {
			t.Errorf("replica MaxOpenConnections = %d, want 7", got)
		}
		return nil
	})
	if replicaCount != len(conf.Replicas) {
		t.Fatalf("found %d replica pools, want %d", replicaCount, len(conf.Replicas))
	}
}
