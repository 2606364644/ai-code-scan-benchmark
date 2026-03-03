package repos

import (
	"context"
	"reflect"
	"time"

	"github.com/gogf/gf/container/gset"
	"gitlab.futunn.com/esop-golang/common_helper/common/enum/code"
	"gitlab.futunn.com/esop-golang/common_helper/common/enum/constant"
	"gitlab.futunn.com/esop-golang/middleware"
	"gitlab.futunn.com/esop-golang/middleware/register"
	"gitlab.futunn.com/esop-golang/sql_trace/consumers"
	"gitlab.futunn.com/esop-micro/grant-biz-svr/internal/app/enum"
	"gitlab.futunn.com/infra/frpc/pkg/errors"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
)

// BaseRepos 基础仓库层
type BaseRepos struct{}

// OfGroup ...
func (b *BaseRepos) OfGroup(ctx context.Context) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		s := gset.NewIntSet(true)
		groupIds := middleware.GetGroupIdsFromCtx(ctx)
		for _, gId := range groupIds {
			s.Add(int(gId))
		}
		if s.Contains(enum.SuperGroupId) {
			return db.Where("`group_id` = `group_id`")
		} else {
			return db.Where("group_id IN ?", groupIds)
		}
	}
}

// OfCompany ...
func (b *BaseRepos) OfCompany(ctx context.Context) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("company_id", middleware.GetCompanyIdFromCtx(ctx))
	}
}

// GetCompanyId ...
func (b *BaseRepos) GetCompanyId(ctx context.Context) int32 {
	return middleware.GetCompanyIdFromCtx(ctx)
}

// GetOperator ...
func (b *BaseRepos) GetOperator(ctx context.Context) *register.Operator {
	return middleware.GetOperatorFromCtx(ctx)
}

func (b *BaseRepos) AddQuery(cond map[string]interface{}) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		for k, v := range cond {
			db = db.Where(k, v)
		}
		return db
	}
}

type FlowHelper struct {
	ctx       context.Context
	configKey string
	model     interface{}
	primaryId int32
	tableName string
	conn      *gorm.DB
}

func GetInstance(ctx context.Context, model interface{}, primaryId int32) (*FlowHelper, error) {
	t := reflect.TypeOf(model)
	//需要为指针
	if t.Kind() != reflect.Ptr {
		return nil, errors.NewErrServiceInternal(code.ErrInvalidArguments.Code, "model should be a ptr")
	}
	v := reflect.ValueOf(model)
	//需要实现接口 Table
	method := v.MethodByName("TableName")
	if !method.IsValid() {
		return nil, errors.NewErrServiceInternal(code.ErrInvalidArguments.Code, "model should has func TableName()")
	}
	retVal := method.Call([]reflect.Value{})
	return &FlowHelper{
		ctx:       ctx,
		configKey: "web_esop2",
		model:     model,
		primaryId: primaryId,
		tableName: retVal[0].String(),
	}, nil
}

func (f *FlowHelper) SetConn(conn *gorm.DB) *FlowHelper {
	f.conn = conn
	return f
}

func (f *FlowHelper) GetConn() (*gorm.DB, error) {
	if f.conn != nil {
		return f.conn, nil
	}
	return gorm.NewDB(f.ctx, f.configKey)
}

func (f *FlowHelper) LogCreate(ctx context.Context) error {
	return f.log(constant.ActionCreate, middleware.GetOperatorFromCtx(ctx))
}

func (f *FlowHelper) LogUpdate(ctx context.Context) error {
	return f.log(constant.ActionUpdate, middleware.GetOperatorFromCtx(ctx))
}

func (f *FlowHelper) LogDelete(ctx context.Context) error {
	return f.log(constant.ActionDelete, middleware.GetOperatorFromCtx(ctx))
}

func (f *FlowHelper) log(action string, op *register.Operator) error {
	//数据库连接
	db, err := f.GetConn()
	if err != nil {
		return err
	}
	consumers.SkipOnce()
	//原始数据
	var row = make(map[string]interface{})
	result := db.Unscoped().Model(f.model).Where("`group_id` = `group_id`").First(&row, f.primaryId)
	if result.Error != nil {
		return result.Error
	}
	delete(row, "id")
	delete(row, "create_time")
	delete(row, "update_time")

	//附加操作的相关数据
	row["action_type"] = action
	row["flow_id"] = f.primaryId
	if op != nil {
		row["operator_type"] = op.Type
		row["operator_id"] = op.Id
		row["operator_name"] = op.Name
	}
	timestamp := time.Now().Unix()
	row["create_time"] = timestamp
	row["update_time"] = timestamp
	//flow表的名字=当前表+flow
	flowTableName := f.tableName + "_flow"
	//保存
	result = db.Table(flowTableName).Create(&row)
	return result.Error
}
