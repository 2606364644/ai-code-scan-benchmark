package query

import (
	"fmt"
	"reflect"

	"github.com/infra/frpc/pkg/thirdparty/db/gorm"
)

const (
	SelectTypeAll = "ALL"
	SelectTypeIds = "IDS"
)

// SelectCondition 跨页全选参数
type SelectCondition struct {
	SelectType  string   // 类型
	Ids         []uint32 // 查询ID
	UnselectIds []uint32 // 排除的ID
	Total       uint32   // 总量
}

func HandleCommonSelect(db *gorm.DB, condition interface{}, column string) (*gorm.DB, bool) {
	elem := reflect.Indirect(reflect.ValueOf(condition))
	SelectTypeValue := elem.FieldByName("SelectType")
	IdsValue := elem.FieldByName("Ids")
	UnsellectIdsValue := elem.FieldByName("UnselectIds")
	TotalValue := elem.FieldByName("Total")
	if SelectTypeValue.Kind() != reflect.String ||
		IdsValue.Kind() != reflect.Slice ||
		IdsValue.Type().Elem().Kind() != reflect.Uint32 ||
		UnsellectIdsValue.Kind() != reflect.Slice ||
		UnsellectIdsValue.Type().Elem().Kind() != reflect.Uint32 ||
		TotalValue.Kind() != reflect.Uint32 {
		return db, false
	}

	c := &SelectCondition{
		SelectType:  SelectTypeValue.String(),
		Ids:         IdsValue.Interface().([]uint32),
		UnselectIds: UnsellectIdsValue.Interface().([]uint32),
		Total:       TotalValue.Interface().(uint32),
	}
	if isIds(c) {
		if len(c.Ids) > 0 {
			db.Where(fmt.Sprintf("%s in (?)", column), c.Ids)
		} else {
			db.Where("1 != 1")
		}
		return db, true
	} else if isAll(c) && len(c.UnselectIds) > 0 {
		db.Where(fmt.Sprintf("%s not in (?)", column), c.UnselectIds)
	}
	return db, false
}
