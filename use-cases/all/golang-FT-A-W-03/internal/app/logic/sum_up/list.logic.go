package sum_up

import (
	"context"
	"strings"

	"gitlab.futunn.com/esop-golang/middleware"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/entity/task_ety"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/infra/adapter"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/infra/repos"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/logic"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/model/dto"
	"gitlab.futunn.com/infra/frpc/pkg/log"
)

type SumUpListLogic struct {
	sumRepos              *repos.SumUpRepos
	taskRepos             *repos.TaskRepos
	taskLogRepos          *repos.TaskLogRepos
	taskDetailEntity      *task_ety.TaskDetail
	companyAdapter        adapter.CompanyAdapter
	employeeAdapter       adapter.EmployeeAdapter
	incentiveAdapter      adapter.IncentivePlanAdapter
	incentiveGrantAdapter adapter.IncentiveGrantPlanAdapter
	taskRateEntity        *task_ety.TaskRate
	rsuAdapter            adapter.RsuAdapter
	optionAdapter         adapter.OptionAdapter
	paymentAdapter        adapter.PaymentCenterAdapter
	trans                 logic.TransactionController
}

func (l *SumUpListLogic) Futu5TaskListSum(ctx context.Context, reqParams *dto.Futu5TaskListReq) (result dto.Futu5TaskListSumItem, err error) {
	companyId := uint32(middleware.GetCompanyIdFromCtx(ctx))
	company, err := l.companyAdapter.GetCompany(ctx, companyId)
	if err != nil {
		log.Warn(ctx, "Futu5TaskListGetCompanyError", log.Uint32("companyId", companyId), log.ErrorField(err))
		return
	}
	currentEmployee, err := l.employeeAdapter.GetByUid(ctx, reqParams.Uid)
	if err != nil {
		log.Warn(ctx, "Futu5TaskListGetByUidError", log.String("uid", reqParams.Uid), log.ErrorField(err))
		return
	}
	marketType := int(company.MarketType)
	statusStr := strings.Join(reqParams.Status, ",")
	queryParams := &dto.TaskDetailQuery{
		CompanyId:      reqParams.CompanyId,
		EmployeeId:     &currentEmployee.Id,
		MarketType:     marketType,
		Status:         &statusStr,
		Type:           reqParams.Type,
		BeginDateStart: reqParams.BeginDateStart,
		BeginDateEnd:   reqParams.BeginDateEnd,
		PageInfo:       reqParams.PageInfo,
	}
	sumInfo, err := l.taskDetailEntity.GetTaskDetailSum(ctx, queryParams)
	if err != nil {
		log.Warn(ctx, "FetchByQueryError", log.Any("logData", map[string]interface{}{
			"companyId":   companyId,
			"queryParams": queryParams,
		}), log.ErrorField(err))
		return
	}
	taskIdList, err := l.taskDetailEntity.GetTaskIdListByQuery(ctx, queryParams)
	if err != nil {
		log.Warn(ctx, "GetTaskIdListByQueryError", log.Any("logData", map[string]interface{}{
			"companyId":   companyId,
			"queryParams": queryParams,
		}), log.ErrorField(err))
		return
	}
	decimalInfo, err := l.taskRateEntity.GetStatistical(ctx, companyId, taskIdList)
	if err != nil {
		log.Warn(ctx, "GetStatisticalError", log.Any("logData", map[string]interface{}{
			"companyId":  companyId,
			"taskIdList": taskIdList,
		}), log.ErrorField(err))
		return
	}
	result = dto.Futu5TaskListSumItem{
		Unsubmit:           sumInfo.UNSUBMIT.Add(sumInfo.PRESUBMIT).StringFixed(2),
		Pending:            sumInfo.PENDING.StringFixed(2),
		Success:            sumInfo.SUCCESS.StringFixed(2),
		SuccessTaxCny:      decimalInfo.ActualTaxCny.StringFixed(2),
		SystemCalcMoneyCny: decimalInfo.ActualExchangeMoneyCny.StringFixed(2),
	}
	return
}
