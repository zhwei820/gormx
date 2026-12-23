package mysqlclient

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"reflect"
	"time"

	// mysql drive
	mysqldriver "github.com/go-sql-driver/mysql"
	"gitlab.matrixport.com/common/log"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"gorm.io/plugin/dbresolver"
)

type DatabaseUriItems struct {
	Host     string `mapstructure:"host"` // {{ip}}:{{port}} eg 192.168.98.10:3806
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
}

// maskSensitiveInfo hide sensitive information
func (d *DatabaseUriItems) maskSensitiveInfo() {
	d.Host = "*"
	d.User = "**"
	d.Password = "**"
}

// uri generate mysql uri
// eg uri is "root:1111@(192.168.98.60:3306)/test?charset=utf8mb4&parseTime=True&loc=Local"
// muse be use utf8mb4 charset
func (d *DatabaseUriItems) uri() string {
	if d.Host == "" || d.User == "" || d.Password == "" || d.Database == "" {
		panic("connect db params that host or user or password or database may be one of the invalid")
	}
	uri := fmt.Sprintf("%s:%s@(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", d.User, d.Password, d.Host, d.Database)
	d.maskSensitiveInfo()
	return uri
}

// DatabaseConf database config
type DatabaseConf struct {
	Host                 string          `mapstructure:"host"` // {{ip}}:{{port}} eg 192.168.98.10:3806
	User                 string          `mapstructure:"user"`
	Password             string          `mapstructure:"password"`
	Database             string          `mapstructure:"database"`
	MaxIdleConns         int             `mapstructure:"maxIdleConns" mapstructure_default:"5"`
	MaxOpenConns         int             `mapstructure:"maxOpenConns" mapstructure_default:"50"`
	LogLevel             logger.LogLevel `mapstructure:"logLevel" mapstructure_default:"2"`
	DefaultStringSize    uint            `mapstructure:"defaultStringSize" mapstructure_default:"255"`
	ConnMaxLifetime      int             `mapstructure:"connMaxLifetime" mapstructure_default:"3600"`
	SqlSlowThresholdMill int             `mapstructure:"sqlSlowThresholdMill" mapstructure_default:"200"`
	AutoMigrate          bool            `mapstructure:"autoMigrate"`

	DisableNestedTransaction bool `mapstructure:"disableNestedTransaction"`

	Replicas []*DatabaseUriItems `mapstructure:"replicas"`

	UseTLS          bool   `mapstructure:"useTls"`
	CertificatePath string `mapstructure:"certificatePath"`
}

func (d *DatabaseConf) fillDefault() {
	if d.Host == "" || d.User == "" || d.Password == "" || d.Database == "" {
		panic("connect db params that host or user or password or database may be one of the invalid")
	}
	if d.MaxIdleConns == 0 {
		d.MaxIdleConns = 5
	}
	if d.MaxOpenConns == 0 {
		d.MaxOpenConns = 50
	}
	if d.LogLevel == 0 {
		d.LogLevel = logger.Error
	}
	if d.DefaultStringSize == 0 {
		d.DefaultStringSize = 255
	}
	if d.ConnMaxLifetime == 0 {
		d.ConnMaxLifetime = 3600 // one hour
	}
	if d.SqlSlowThresholdMill == 0 {
		d.SqlSlowThresholdMill = 200 // 200 millisecond
	}
}

// uri generate mysql uri
// eg uri is "root:1111@(192.168.98.60:3306)/test?charset=utf8mb4&parseTime=True&loc=Local"
// muse be use utf8mb4 charset
func (d *DatabaseConf) uri() string {
	d.fillDefault()
	uri := fmt.Sprintf("%s:%s@(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", d.User, d.Password, d.Host, d.Database)
	d.maskSensitiveInfo()
	return uri
}

// allURIs generate the mysql URI of primary and replica, then mask secret,
// then d is safe to log.
func (d *DatabaseConf) allURIs() (primary string, replicas []string) {
	primary = d.uri()
	replicas = make([]string, 0, len(d.Replicas))
	for _, replicaConf := range d.Replicas {
		replicas = append(replicas, replicaConf.uri())
	}
	return primary, replicas
}

// maskSensitiveInfo hide sensitive information
func (d *DatabaseConf) maskSensitiveInfo() {
	d.Host = "*"
	d.User = "**"
	d.Password = "**"
}

// ReplicasTag  if replicas configured, usage: db.Clauses(dbresolver.Use(mysqlclient.ReplicasTag))
const ReplicasTag = "db_replicas_tag"

func setupTLS(uri string, dbConf *DatabaseConf) (string, error) {
	if dbConf.CertificatePath != "" {
		pem, err := os.ReadFile(dbConf.CertificatePath)
		if err != nil {
			return "", err
		}
		rootCertPool := x509.NewCertPool()
		if ok := rootCertPool.AppendCertsFromPEM(pem); !ok {
			return "", errors.New("failed to append certs from pem")
		}
		if err := mysqldriver.RegisterTLSConfig("custom-tls", &tls.Config{
			RootCAs:    rootCertPool,
			MinVersion: tls.VersionTLS12,
		}); err != nil {
			return "", err
		}
		uri += "&tls=custom-tls"
	} else {
		uri += "&tls=skip-verify"
	}
	return uri, nil
}

// NewMysqlDB 创建到mysql的链接
func NewMysqlDB(dbConf *DatabaseConf) *gorm.DB {
	// primary and replica URI generated here and their secret masked, so `InfoZ(dbConf)` is ok
	uri, replicaURIs := dbConf.allURIs()
	var err error
	if dbConf.LogLevel == logger.Silent {
		log.ErrorZ(context.Background(),
			"Please think again, do you really need to close the mysql log? "+
				"It is really important and it is recommended to set the error level that is 2!")
	}
	log.InfoZ(context.Background(), "connect db params", zap.Reflect("db_conf", dbConf))
	newLogger := NewLogger(
		logger.Config{
			SlowThreshold:             time.Millisecond * time.Duration(dbConf.SqlSlowThresholdMill),
			LogLevel:                  dbConf.LogLevel,
			IgnoreRecordNotFoundError: true,
		})

	if dbConf.UseTLS {
		uri, err = setupTLS(uri, dbConf)
		if err != nil {
			panic(err)
		}
	}

	dialect := mysql.New(mysql.Config{DSN: uri, DefaultStringSize: dbConf.DefaultStringSize})
	log.InfoZ(context.Background(), "connect db start")

	db, err := gorm.Open(dialect, &gorm.Config{
		Logger:                                   newLogger,
		DisableForeignKeyConstraintWhenMigrating: true,
		AllowGlobalUpdate:                        false,
		DisableNestedTransaction:                 dbConf.DisableNestedTransaction,
	})
	if err != nil {
		panic(err)
	}
	db.Clauses(UseReplicasExpression())
	db.Scopes(UseReplicasScope)
	if len(replicaURIs) > 0 {
		resolverConf := dbresolver.Config{TraceResolverMode: true}
		for _, replicaURI := range replicaURIs {
			resolverConf.Replicas = append(resolverConf.Replicas, mysql.Open(replicaURI))
		}

		resolver := dbresolver.Register(resolverConf, ReplicasTag).
			SetMaxIdleConns(dbConf.MaxIdleConns).
			SetMaxOpenConns(dbConf.MaxOpenConns).
			SetConnMaxLifetime(time.Second * time.Duration(dbConf.ConnMaxLifetime))

		if err := db.Use(resolver); err != nil {
			panic(err)
		}
	}
	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	sqlDB.SetMaxIdleConns(dbConf.MaxIdleConns)
	sqlDB.SetMaxOpenConns(dbConf.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Second * time.Duration(dbConf.ConnMaxLifetime))

	log.InfoZ(context.Background(), "connect db success")
	return db
}

// UseReplicasScope usage: db.Scopes(mysqlclient.UseReplicasScope)
func UseReplicasScope(db *gorm.DB) *gorm.DB {
	return db.Clauses(dbresolver.Use(ReplicasTag))
}

// UseReplicasExpression  usage: db.Clauses(mysqlclient.UseReplicasExpression())
func UseReplicasExpression() clause.Expression {
	return dbresolver.Use(ReplicasTag)
}

// RangeWithPage 遍历表里面的数据，
// results 必须一个是 slice
// 为了性能，这里只支持raw sql语句，支持sql里面的参数传递
// 用法示例如下:
//
//		type UserInfo struct {
//			UserID string `json:"user_id" gorm:"index"`
//			Age    int    `json:"age"`
//			Email  string `json:"email`
//		}
//		type info struct {
//			UserID string `json:"user_id"`
//			Age    int    `json:"age"`
//		}
//	 sqlStmt := "select user_id, age from user_info"
//		var results []info
//		for val := range mc.Range(db, &results, sqlStmt) {
//		if v, ok := val.(info); ok {
//			.....
//		  }
//		}
func RangeWithPage(ctx context.Context, db *gorm.DB, pageSize int, results interface{}, originSQL string, args ...interface{}) <-chan interface{} {
	if pageSize == 0 {
		pageSize = 2000
	}
	resultsChan := make(chan interface{}, pageSize)
	go func(pageSize int, originSql string, args ...interface{}) {
		page := 1
		defer func() {
			if err := recover(); err != nil {
				log.ErrorZ(ctx, "range get row unknown error", zap.Reflect("error", err), zap.String("sql", originSql))
			}
			close(resultsChan)
		}()
		for {
			startIndex := (page - 1) * pageSize
			sql := originSql + fmt.Sprintf(" limit %d,%d", startIndex, pageSize)
			resultDB := db.Raw(sql, args...).Scan(results)
			if resultDB.Error != nil {
				log.ErrorZ(ctx, "range get row error", zap.Error(resultDB.Error), zap.String("sql", sql))
				return
			}
			if resultDB.RowsAffected == 0 {
				return
			}
			v := reflect.ValueOf(results).Elem()
			if v.Kind() != reflect.Slice {
				panic("results not slice")
			}
			total := v.Len()
			if total == 0 {
				return
			}
			index := 0
			for ; index < total; index++ {
				resultsChan <- v.Index(index).Interface()
			}
			if index < pageSize {
				return
			}
			page++
		}
	}(pageSize, originSQL, args...)
	return resultsChan
}
