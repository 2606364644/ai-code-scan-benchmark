package middleware

import (
	"context"
	"sync"
	"time"

	"github.com/go-kit/kit/endpoint"
	"github.com/go-sql-driver/mysql"
	"gitlab.futunn.com/infra/frpc/pkg/log"
	"gitlab.futunn.com/infra/frpc/pkg/middleware"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
)

func init() {
	middleware.AddServerFilterChain(RegisterAccessLog)
	//middleware.AddServerFilterChain(RegisterDisable)
}

var (
	initOnce    sync.Once
	dbConfigKey DbConfigKey
)

type DbConfigKey struct {
	DbKey string `toml:"db_key"`
}

func RegisterAccessLog(next endpoint.Endpoint) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		initConf(ctx)
		s := time.Now().UnixMilli()
		rsp, err := next(ctx, request)
		e := time.Now().UnixMilli()

		// 开启协程,异步处理
		go func() {
			defer func() {
				if r := recover(); r != nil {
					log.Error(ctx, "[AccessLog]Recovering from Panic:", log.Any("recover", r))
				}
			}()
			// 组装数据
			logData := getLogData(ctx, request, rsp, s/1000, e-s, err)
			// 计算当前应该存哪个月
			month := time.Now().Format("200601")
			_ = save(ctx, month, logData)
		}()

		return rsp, err
	}
}

func TableName(month string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Table("system_access_log_" + month)
	}
}

func save(ctx context.Context, month string, data map[string]interface{}) error {
	db, err := gorm.NewDB(ctx, dbConfigKey.DbKey)
	if err != nil {
		log.Error(ctx, "[AccessLog]Failed to open DB", log.Any("err", err))
		return err
	}
	result := db.Scopes(TableName(month)).Create(&data)
	if result.Error != nil {
		if mysqlErr, ok := result.Error.(*mysql.MySQLError); ok && mysqlErr.Number == 1146 {
			// system_access_log_{month} 表不存在，先创建这张表
			err = autoCreateTable(ctx, 1)
			if err != nil {
				// 如果创建表发生失败,则直接返回,不然会陷入递归死循环
				return err
			}
			return save(ctx, month, data)
		}
		log.Error(ctx, "[AccessLog]failed to open", log.Any("err", result.Error), log.Any("month", month), log.Any("data", data))
		return result.Error
	}
	return nil
}
