package mysqlclient

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const uriTestDatabase = "test"

// NewMysqlDB logs the whole config with zap.Reflect right after generating the uris,
// so no credential, the replicas' included, may be left in it by then.
func Test_allURIsMasksEveryCredential(t *testing.T) {
	t.Parallel()
	conf := &DatabaseConf{
		Host:     "10.0.0.1:3306",
		User:     "primary_user",
		Password: "primary_secret",
		Database: uriTestDatabase,
		Replicas: []*DatabaseUriItems{
			{Host: "10.0.0.2:3306", User: "replica_user_1", Password: "replica_secret_1", Database: uriTestDatabase},
			{Host: "10.0.0.3:3306", User: "replica_user_2", Password: "replica_secret_2", Database: uriTestDatabase},
		},
	}

	primary, replicas := conf.allURIs()

	assert.Equal(t, "primary_user:primary_secret@(10.0.0.1:3306)/test?charset=utf8mb4&parseTime=True&loc=Local", primary)
	assert.Equal(t, []string{
		"replica_user_1:replica_secret_1@(10.0.0.2:3306)/test?charset=utf8mb4&parseTime=True&loc=Local",
		"replica_user_2:replica_secret_2@(10.0.0.3:3306)/test?charset=utf8mb4&parseTime=True&loc=Local",
	}, replicas)

	buf, err := zapcore.NewJSONEncoder(zapcore.EncoderConfig{}).
		EncodeEntry(zapcore.Entry{}, []zapcore.Field{zap.Reflect("db_conf", conf)})
	if err != nil {
		t.Fatalf("encode db_conf: %v", err)
	}
	logged := buf.String()
	for _, sensitive := range []string{
		"10.0.0.1", "primary_user", "primary_secret",
		"10.0.0.2", "replica_user_1", "replica_secret_1",
		"10.0.0.3", "replica_user_2", "replica_secret_2",
	} {
		assert.NotContains(t, logged, sensitive)
	}
}

func Test_allURIsWithoutReplicas(t *testing.T) {
	t.Parallel()
	conf := &DatabaseConf{Host: "10.0.0.1:3306", User: "primary_user", Password: "primary_secret", Database: uriTestDatabase}

	primary, replicas := conf.allURIs()

	assert.Equal(t, "primary_user:primary_secret@(10.0.0.1:3306)/test?charset=utf8mb4&parseTime=True&loc=Local", primary)
	assert.Empty(t, replicas)
}
