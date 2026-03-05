

package std_data_mng

import (
	"context"

	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/model/db/base"
	"gitlab.futunn.com/infra/frpc/pkg/log"
	"gitlab.futunn.com/infra/frpc/pkg/metric"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
)

func (e *BizTypeInfo) TableName() string {
	return "biz_type_info"
}

type TableBizTypeInfo struct {
	db *gorm.DB
}

func NewTableBizTypeInfo(db *gorm.DB) TableBizTypeInfo {
	return TableBizTypeInfo{db: db}
}

var bizTypeInfoFilterFields = []string{

	"market",
	"biz_type",
}

func bizTypeInfoChainBefore(db *gorm.DB, opts map[base.SqlArg]interface{}) *gorm.DB {
	return db
}

func (t TableBizTypeInfo) QueryList(ctx context.Context, opts map[base.SqlArg]interface{}) ([]BizTypeInfo, error) {
	metric.Inc("TableBizTypeInfo_QueryList_cnt", 1)
	var recs []BizTypeInfo
	err := base.QueryList(t.db, &recs, opts, bizTypeInfoFilterFields, bizTypeInfoChainBefore)
	if err != nil {
		log.Warnf(ctx, "biz_type_info QueryList error: %v", err)
		metric.Alert("TableBizTypeInfo_QueryListError", 1)
	}
	return recs, err
}

func (t TableBizTypeInfo) Count(ctx context.Context, opts map[base.SqlArg]interface{}) (int64, error) {
	metric.Inc("TableBizTypeInfo_Count_cnt", 1)
	count, err := base.Count(t.db, &BizTypeInfo{}, opts, bizTypeInfoFilterFields, bizTypeInfoChainBefore)
	if err != nil {
		log.Warnf(ctx, "biz_type_info Count error: %v", err)
		metric.Alert("TableBizTypeInfo_CountError", 1)
	}
	return count, err
}
