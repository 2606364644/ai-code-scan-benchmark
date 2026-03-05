package repos

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"gitlab.futunn.com/esop-golang/util_basic/xentity"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/errors"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/log"
)

type GetListParam struct {
	Paginator  *xentity.Paginator
	Conditions map[string]interface{}
	Columns    []string
	Order      string
}

type Result struct {
	SumNum int64
}

func NewDetailDB(ctx context.Context) (*gorm.DB, error) {
	db, err := gorm.NewDB(ctx, "ins_due_diligence")
	if err != nil {
		log.ErrorWithReport(ctx, "编排层获取db链接错误", log.ErrorField(err))
		return nil, errors.NewErrTypeSystem(ctx)
	}
	return db, nil
}

type BaseRepos[M Model] struct {
	db *gorm.DB
}

func (b *BaseRepos[M]) AddQuery(cond map[string]interface{}) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		for k, v := range cond {
			db = db.Where(k, v)
		}
		return db
	}
}

func (b *BaseRepos[M]) SetDB(db *gorm.DB) *BaseRepos[M] {
	b.db = db
	return b
}

func (b *BaseRepos[M]) GetDB() *gorm.DB {
	return b.db
}

type TransactionFunc func() error

func (b *BaseRepos[M]) Transaction(f TransactionFunc) error {
	db := b.db
	err := b.db.Transaction(func(tx *gorm.DB) error {
		b.db = tx
		return f()
	})
	b.db = db
	return err
}

func (b *BaseRepos[M]) Create(ctx context.Context, m M) error {
	if err := b.db.Create(m).Error; err != nil {
		log.ErrorWithReport(ctx, "创建失败", log.ErrorField(err))
		return err
	}
	return nil
}

func (b *BaseRepos[M]) BatchCreate(ctx context.Context, models []M) error {

	if err := b.db.Create(models).Error; err != nil {
		log.ErrorWithReport(ctx, "批量创建失败", log.ErrorField(err))
		return err
	}
	return nil
}

func (b *BaseRepos[M]) CreateInBatches(ctx context.Context, models []M, size int) error {
	log.Info(ctx, "批量创建数据", log.Any("size", size), log.Any("len", len(models)))
	if err := b.db.CreateInBatches(models, size).Error; err != nil {
		log.ErrorWithReport(ctx, "分批创建失败", log.ErrorField(err))
		return err
	}
	return nil
}

func (b *BaseRepos[M]) Info(ctx context.Context, conditions map[string]interface{}, columns []string) (M, error) {
	info := new(M)

	err := b.db.Select(columns).Scopes(b.AddQuery(conditions)).First(info).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		log.ErrorWithReport(ctx, "查询数据失败", log.ErrorField(err))
		return nil, err
	}
	return *info, nil
}

func (b *BaseRepos[M]) List(ctx context.Context, conditions map[string]interface{}, columns []string, order string) ([]M, error) {
	query := b.db
	if len(columns) > 0 {
		query = query.Select(columns)
	}
	query = query.Scopes(b.AddQuery(conditions))
	if len(order) > 0 {
		query.Order(order)
	}
	list := make([]M, 0, 10)
	if err := query.Find(&list).Error; err != nil {
		log.ErrorWithReport(ctx, "查询数据失败", log.ErrorField(err))
		return nil, err
	}
	return list, nil
}

func (b *BaseRepos[M]) Update(ctx context.Context, updateFields []string, conditions map[string]interface{}, m M) error {
	if err := b.db.Select(updateFields).Scopes(b.AddQuery(conditions)).Updates(m).Error; err != nil {
		log.ErrorWithReport(ctx, "修改数据失败", log.ErrorField(err))
		return err
	}
	return nil
}

func (b *BaseRepos[M]) UpdateMap(ctx context.Context, conditions map[string]interface{}, updateInfo map[string]interface{}) error {
	info := new(M)
	if err := b.db.Model(info).Scopes(b.AddQuery(conditions)).Updates(updateInfo).Error; err != nil {
		log.ErrorWithReport(ctx, "修改数据失败", log.ErrorField(err))
		return err
	}
	return nil
}

func (b *BaseRepos[M]) Delete(ctx context.Context, conditions map[string]interface{}) error {
	info := new(M)
	err := b.db.Scopes(b.AddQuery(conditions)).Delete(info).Error
	if err != nil {
		log.ErrorWithReport(ctx, "删除数据失败", log.ErrorField(err))
		return err
	}
	return nil
}

func (b *BaseRepos[M]) SumNumByCond(ctx context.Context, field string, conditions map[string]interface{}) (int64, error) {
	var result Result
	query := b.db.Model(new(M)).Select("sum(" + field + ") as sum_num")
	for cond, val := range conditions {
		query.Where(cond, val)
	}
	if err := query.Find(&result).Error; err != nil {
		log.ErrorWithReport(ctx, "sum数量失败", log.ErrorField(err))
		return 0, err
	}
	return result.SumNum, nil
}

func (b *BaseRepos[M]) CountNumByCond(ctx context.Context, conditions map[string]interface{}) (int64, error) {
	total := int64(0)
	query := b.db.Model(new(M))
	for cond, val := range conditions {
		query.Where(cond, val)
	}
	if err := query.Count(&total).Error; err != nil {
		log.ErrorWithReport(ctx, "count数量失败", log.ErrorField(err))
		return 0, err
	}
	return total, nil
}

func (b *BaseRepos[M]) GetPaginatedList(ctx context.Context, params *GetListParam) ([]M, error) {
	var list []M
	query := b.db
	for cond, val := range params.Conditions {
		query = query.Where(cond, val)
	}

	var total int64
	err := query.Select(params.Columns).
		Offset(int((params.Paginator.PageNum - 1) * params.Paginator.PageSize)).
		Limit(int(params.Paginator.PageSize)).
		Order(params.Order).
		Find(&list).Offset(-1).Limit(-1).Count(&total).Error

	if err != nil {
		log.ErrorWithReport(ctx, "BaseRepos_GetPaginatedList失败", log.ErrorField(err))
		return nil, err
	}
	params.Paginator.SetTotalCount(total, len(list))
	return list, nil
}

func (b *BaseRepos[M]) GetColumnId(ctx context.Context, conditions map[string]interface{}, column string) ([]uint32, error) {
	query := b.db.Model(new(M)).Scopes(b.AddQuery(conditions)).Select([]string{column})
	var cid []uint32
	if err := query.Scan(&cid).Error; err != nil {
		log.ErrorWithReport(ctx, "查询数据失败", log.ErrorField(err))
		return nil, err
	}
	return cid, nil
}

func (b *BaseRepos[M]) First(ctx context.Context, conditions map[string]interface{}, columns []string, order string) (M, error) {
	info := new(M)

	err := b.db.Select(columns).Scopes(b.AddQuery(conditions)).Order(order).First(info).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		log.ErrorWithReport(ctx, "查询数据失败", log.ErrorField(err))
		return nil, err
	}
	return *info, nil
}

type ChunkHandleParam struct {
	Cond      map[string]interface{}
	Columns   []string
	PageSize  int
	IgnoreErr bool
}

func (b *BaseRepos[M]) PaginateHandle(ctx context.Context, params *ChunkHandleParam, handle func(context.Context, []M) error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic with: %v", r)
		}
	}()

	if params.PageSize <= 0 || params.PageSize > 100 {
		params.PageSize = 100
	}
	var offsetId = 0

	for {
		var (
			list  []M
			query = b.db.Scopes(b.AddQuery(params.Cond)).Where("id > ?", offsetId)
		)

		err = query.Select(params.Columns).
			Limit(params.PageSize).
			Order("id ASC").
			Find(&list).Error
		if err != nil {
			log.Error(ctx, "PaginateHandle_err", log.ErrorField(err))
			return
		}

		if len(list) == 0 {
			break
		}
		lastData := list[len(list)-1]
		v := reflect.Indirect(reflect.ValueOf(lastData))
		t := v.Type()
		if t.Kind() != reflect.Struct {
			err = fmt.Errorf("the type of slices element is not struct")
			return
		}
		for i := 0; i < t.NumField(); i++ {
			if strings.ToLower(t.Field(i).Name) == "id" {
				toInt := v.Field(i).Uint()
				offsetId = int(toInt)
				break
			}
		}
		if offsetId == 0 {
			err = fmt.Errorf("不存在id字段")
			return
		}

		if errHandle := handle(ctx, list); errHandle != nil && !params.IgnoreErr {
			log.Error(ctx, "PaginateHandle_handle_err", log.ErrorField(errHandle))
			err = errHandle
			return
		}

	}
	return
}
