package testutils

import (
	"context"
	"testing"

	"github.com/ai-workers-army/template/backdend-api-gin/internal/config"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/repositories"
	"github.com/ai-workers-army/template/backdend-api-gin/internal/utils"
	"github.com/stretchr/testify/assert"

	"go.mongodb.org/mongo-driver/mongo"
)

type TestEnv struct {
	Ctx        context.Context
	DB         repositories.Repository
	Collection *mongo.Collection
}

func SetupTestEnv(t *testing.T, collectionName string) *TestEnv {
	// 加载环境变量
	utils.LoadEnv()

	// 加载配置
	cfg, err := config.Load()
	assert.NoError(t, err)

	// 创建数据库连接
	db, err := repositories.NewDatabase(cfg)
	assert.NoError(t, err)

	// 返回上下文、db 和对应集合
	return &TestEnv{
		Ctx:        context.Background(),
		DB:         db,
		Collection: db.Collection(collectionName),
	}
}
