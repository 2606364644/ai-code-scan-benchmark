package repos

import (
	"context"
	"strings"

	"github.com/esop-micro/foreign-exchange-biz-svr/internal/app/enum"
	"github.com/esop-micro/foreign-exchange-biz-svr/internal/app/helper/logger"
	query2 "github.com/esop-micro/foreign-exchange-biz-svr/internal/app/helper/query"
	"github.com/esop-micro/foreign-exchange-biz-svr/internal/app/infra/repos/db_client"
	"github.com/esop-micro/foreign-exchange-biz-svr/internal/app/model/db/web_esop2"
	"github.com/esop-micro/foreign-exchange-biz-svr/internal/app/model/dto"
	"github.com/infra/frpc/pkg/errors"
	"github.com/infra/frpc/pkg/log"
	"github.com/infra/frpc/pkg/thirdparty/db/gorm"
	"github.com/integrated-crm/db_util"
)

type ForeignExchangeTaskDetail struct {
	BaseRepos
	store db_client.DBStoreInterface
}

func (f *ForeignExchangeTaskDetail) GetTaskIdList(ctx context.Context, query *dto.TaskDetailQuery) (list []uint32, err error) {
	selector, err := f.buildDbByQuery(ctx, query)
	if err != nil {
		return nil, err
	}
	selector.Scopes(f.OfGroup(ctx, nil))
	err = selector.Select("id").Pluck("id", &list).Error
	if err != nil {
		logger.ReportErr(ctx, "查询结汇任务Id错误", log.ErrorField(err), log.Any("query", query))
		return nil, errors.NewErrBadRequest(enum.DBErrorCode, err.Error())
	}
	return list, nil
}

func (f *ForeignExchangeTaskDetail) buildDbByQuery(ctx context.Context, query *dto.TaskDetailQuery) (*gorm.DB, error) {
	if query.CompanyId == nil {
		logger.ReportErr(ctx, "queryCompanyIdIsNull", log.Any("query", query))
		return nil, errors.NewErrBadRequest(enum.ClientErrorCode, "companyId is null")
	}
	selector := db_util.GetDb(ctx).Debug().Model(&web_esop2.ForeignExchangeTaskDetail{}).Where("company_id = ?", *query.CompanyId)
	if query.EmployeeId != nil {
		selector.Where("employee_id = ? ", *query.EmployeeId)
	}
	if query.Status != nil && !strings.EqualFold(*query.Status, "") {
		status := *query.Status
		if status == enum.TaskDelete {
			selector.Where("delete_time > ?", 0).Unscoped()
		} else {
			selector.Where("status in ?", strings.Split(status, ","))
		}
	}
	if query.Type != nil && !strings.EqualFold(*query.Type, "") {
		queryType := *query.Type

		if strings.Contains(queryType, ",") && strings.Contains(queryType, enum.TaskTypeAdr) {
			selector.Where("type in ?", strings.Split(queryType, ","))
		} else {
			selector.Where("type = ?", *query.Type)
		}
	}
	if query.UniqueId != nil && *query.UniqueId != "" {
		selector.Where("unique_id = ?", *query.UniqueId)
	}

	if len(query.UniqueIdList) > 0 {
		selector.Where("unique_id in (?)", query.UniqueIdList)
	}

	if query.BeginDateStart != nil && !strings.EqualFold(*query.BeginDateStart, "") {
		startInt, err := f.dateToTimestamp(ctx, *query.BeginDateStart, true, query.MarketType)
		if err != nil {
			return nil, err
		}
		selector.Where("begin_time >= ?", startInt)
	}
	if query.BeginDateEnd != nil && !strings.EqualFold(*query.BeginDateEnd, "") {
		endInt, err := f.dateToTimestamp(ctx, *query.BeginDateEnd, false, query.MarketType)
		if err != nil {
			return nil, err
		}
		selector.Where("begin_time <= ?", endInt)
	}

	if query.SubmitDateStart != nil && !strings.EqualFold(*query.SubmitDateStart, "") {
		startInt, err := f.dateToTimestamp(ctx, *query.SubmitDateStart, true, query.MarketType)
		if err != nil {
			return nil, err
		}
		selector.Where("submit_time >= ?", startInt)
	}
	if query.SubmitDateEnd != nil && !strings.EqualFold(*query.SubmitDateEnd, "") {
		endInt, err := f.dateToTimestamp(ctx, *query.SubmitDateEnd, false, query.MarketType)
		if err != nil {
			return nil, err
		}
		selector.Where("submit_time <= ?", endInt)
	}

	if query.FinishDateStart != nil && !strings.EqualFold(*query.FinishDateStart, "") {
		startInt, err := f.dateToTimestamp(ctx, *query.FinishDateStart, true, query.MarketType)
		if err != nil {
			return nil, err
		}
		selector.Where("finish_time >= ?", startInt)
	}
	if query.FinishDateEnd != nil && !strings.EqualFold(*query.FinishDateEnd, "") {
		endInt, err := f.dateToTimestamp(ctx, *query.FinishDateEnd, false, query.MarketType)
		if err != nil {
			return nil, err
		}
		selector.Where("finish_time <= ?", endInt)
	}
	if query.EmployeeIdList != nil {
		selector.Where("employee_id in ?", query.EmployeeIdList)
	}

	if query.SelectType != "" {
		var ok bool
		selector, ok = query2.HandleCommonSelect(selector, query, "id")
		if !ok {
			logger.Warn(ctx, "跨页全选未执行", log.Any("query", query))
		}
	}

	if len(query.GrantIds) > 0 {
		selector.Where("grant_id in ?", query.GrantIds)
	}

	return selector, nil
}
