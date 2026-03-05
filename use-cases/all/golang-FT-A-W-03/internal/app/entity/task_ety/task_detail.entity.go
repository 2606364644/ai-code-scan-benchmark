package task_ety

import (
	"context"

	"github.com/golang/protobuf/proto"
	"github.com/shopspring/decimal"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/enum"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/helper/query"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/infra/repos"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/model/db/web_esop2"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/model/dto"
)

type TaskDetailReadWriter interface {
	FetchTaskDetails(ctx context.Context, query *dto.TaskDetailQuery) ([]*web_esop2.ForeignExchangeTaskDetail, int64, error)
	FetchTaskDetailsWithOutDecrypt(ctx context.Context, query *dto.TaskDetailQuery, fields []string) (list []*web_esop2.ForeignExchangeTaskDetail, total int64, err error)
	FetchTaskDetailSumList(ctx context.Context, query *dto.TaskDetailQuery) (list []*dto.TaskDetailStatistical, err error)
	GetTaskIdList(ctx context.Context, query *dto.TaskDetailQuery) (list []uint32, err error)
	GetTransferTaxGroupBySumUpId(ctx context.Context, sumUpIds []uint32) ([]*web_esop2.ForeignExchangeTaskDetail, error)
	GetNotTransferTaxTaskList(ctx context.Context, sumUpIds []uint32) ([]*web_esop2.ForeignExchangeTaskDetail, error)
	Count(ctx context.Context, query *dto.TaskDetailQuery) (int64, error)
	Exists(ctx context.Context, query *dto.TaskDetailQuery) (bool, error)
	Create(ctx context.Context, task *web_esop2.ForeignExchangeTaskDetail) error
	GetOne(ctx context.Context, query *dto.TaskDetailQuery) (*web_esop2.ForeignExchangeTaskDetail, error)
	GetOneWithOutDecrypt(ctx context.Context, query *dto.TaskDetailQuery) (*web_esop2.ForeignExchangeTaskDetail, error)
	GetOneById(ctx context.Context, id int32) (*web_esop2.ForeignExchangeTaskDetail, error)
	Update(ctx context.Context, companyId int32, taskId uint32, status string, updateData map[string]interface{}) (int64, error)
	UpdateCurrency(ctx context.Context, companyId int32, employeeId int32, taskId int32, currency string) (int64, error)
	UpdateStatusWithIds(ctx context.Context, companyId int32, taskIds []int32, oldStatus, newStatus string) (int64, error)
	UpdateStatusWithSumUpIds(ctx context.Context, companyId int32, taskIds []uint32, data map[string]interface{}) (int64, error)
	GetEmployeeCountAndTaskCount(ctx context.Context, query *dto.TaskDetailQuery) (data *dto.TaskSum, err error)
	GetSum(ctx context.Context, query *dto.TaskDetailQuery) (data *dto.TaskSum, err error)
	GetTaskListWhitTaskNoListUnDecrypt(ctx context.Context, taskNoList []string, columns []string) ([]*web_esop2.ForeignExchangeTaskDetail, error)
}

type TaskDetail struct {
	repos TaskDetailReadWriter
}

func NewTaskDetail(repos TaskDetailReadWriter) *TaskDetail {
	return &TaskDetail{repos: repos}
}

func (t *TaskDetail) Exists(ctx context.Context, query *dto.TaskDetailQuery) (bool, error) {
	return t.repos.Exists(ctx, query)
}

func (t *TaskDetail) MakeDto(dbData *web_esop2.ForeignExchangeTaskDetail) *dto.TaskDetail {
	return &dto.TaskDetail{
		Id:              dbData.Id,
		SumUpId:         dbData.SumUpId,
		CompanyId:       dbData.CompanyId,
		TaskNo:          dbData.TaskNo,
		GroupId:         dbData.GroupId,
		EmployeeId:      dbData.EmployeeId,
		AssetSourceId:   dbData.AssetSourceId,
		Uid:             dbData.Uid,
		AccountId:       dbData.AccountId,
		Type:            dbData.Type,
		UniqueId:        dbData.UniqueId,
		GrantId:         dbData.GrantId,
		GrantCode:       dbData.GrantCode,
		ClosePrice:      dbData.ClosePrice,
		Tax:             dbData.Tax,
		Fee:             dbData.Fee,
		Cost:            dbData.Cost,
		Turnover:        dbData.Turnover,
		FilledQuantity:  dbData.FilledQuantity,
		TradeCost:       dbData.TradeCost,
		Reason:          dbData.Reason,
		SystemCalcMoney: dbData.SystemCalcMoney,
		Currency:        dbData.Currency,
		Status:          dbData.Status,
		Date:            dbData.Date,
		SubmitTime:      dbData.SubmitTime,
		BeginTime:       dbData.BeginTime,
		FinishTime:      dbData.FinishTime,
		CreateType:      dbData.CreateType,
	}
}

func (t *TaskDetail) GetOne(ctx context.Context, query *dto.TaskDetailQuery) (*dto.TaskDetail, error) {
	res, err := t.repos.GetOne(ctx, query)
	if err != nil {
		return nil, err
	}
	return t.MakeDto(res), nil
}
func (t *TaskDetail) GetTaskListWhitTaskNoListUnDecrypt(ctx context.Context, taskNoList []string, columns []string) ([]*dto.TaskDetail, error) {
	list, err := t.repos.GetTaskListWhitTaskNoListUnDecrypt(ctx, taskNoList, columns)
	if err != nil {
		return nil, err
	}
	res := make([]*dto.TaskDetail, 0, len(list))
	for _, item := range list {
		res = append(res, t.MakeDto(item))
	}
	return res, nil
}
func (t *TaskDetail) GetOneWithOutDecrypt(ctx context.Context, query *dto.TaskDetailQuery) (*dto.TaskDetail, error) {
	res, err := t.repos.GetOneWithOutDecrypt(ctx, query)
	if err != nil {
		return nil, err
	}
	return t.MakeDto(res), nil
}

func (t *TaskDetail) GetOneById(ctx context.Context, id int32) (*dto.TaskDetail, error) {
	res, err := t.repos.GetOneById(ctx, id)
	if err != nil {
		return nil, err
	}
	return t.MakeDto(res), nil
}

func (t *TaskDetail) GetSumByIds(ctx context.Context, companyId uint32, ids []uint32) (*dto.TaskSum, error) {
	cond := &dto.TaskDetailQuery{}
	cond.CompanyId = &companyId
	cond.SelectType = query.SelectTypeIds
	cond.Ids = ids
	res, err := t.repos.GetSum(ctx, cond)
	if err != nil {
		return nil, err
	}
	return res, nil
}
func (t *TaskDetail) GetEmployeeCountAndTaskCount(ctx context.Context, companyId uint32, ids []uint32, status string) (data *dto.TaskSum, err error) {
	cond := &dto.TaskDetailQuery{}
	cond.CompanyId = &companyId
	cond.SelectType = query.SelectTypeIds
	cond.Status = &status
	cond.Ids = ids
	res, err := t.repos.GetEmployeeCountAndTaskCount(ctx, cond)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (t *TaskDetail) Create(ctx context.Context, task *dto.TaskDetail) error {
	if task.CreateType == "" {
		task.CreateType = enum.CreateTypeAuto
	}
	dbData := &web_esop2.ForeignExchangeTaskDetail{
		CompanyId:               task.CompanyId,
		TaskNo:                  task.TaskNo,
		GroupId:                 task.GroupId,
		EmployeeId:              task.EmployeeId,
		AssetSourceId:           task.AssetSourceId,
		Uid:                     task.Uid,
		AccountId:               task.AccountId,
		Type:                    task.Type,
		UniqueId:                task.UniqueId,
		GrantId:                 task.GrantId,
		GrantCode:               task.GrantCode,
		Tax:                     task.Tax,
		Fee:                     task.Fee,
		Cost:                    task.Cost,
		Turnover:                task.Turnover,
		FilledQuantity:          task.FilledQuantity,
		TradeCost:               task.TradeCost,
		Reason:                  task.Reason,
		Currency:                task.Currency,
		Status:                  task.Status,
		Date:                    task.Date,
		BeginTime:               task.BeginTime,
		SystemCalcMoney:         task.SystemCalcMoney,
		OriginalSystemCalcMoney: task.SystemCalcMoney,
		SubType:                 task.SubType,
		CreateType:              task.CreateType,
		ClosePrice:              task.ClosePrice,
	}
	err := t.repos.Create(ctx, dbData)
	if err != nil {
		return err
	}
	task.Id = dbData.Id
	return nil
}

func (t *TaskDetail) UpdateStatusWithIds(ctx context.Context, companyId int32, taskIds []int32, oldStatus, newStatus string) (int64, error) {
	return t.repos.UpdateStatusWithIds(ctx, companyId, taskIds, oldStatus, newStatus)
}
func (t *TaskDetail) UpdateStatusWithSumUpIds(ctx context.Context, companyId int32, taskIds []uint32, data map[string]interface{}) (int64, error) {
	return t.repos.UpdateStatusWithSumUpIds(ctx, companyId, taskIds, data)
}
func (t *TaskDetail) Update(ctx context.Context, companyId int32, taskId uint32, status string, updateData map[string]interface{}) (int64, error) {
	return t.repos.Update(ctx, companyId, taskId, status, updateData)
}
func (t *TaskDetail) UpdateCurrency(ctx context.Context, companyId int32, employeeId int32, taskId int32, currency string) (int64, error) {
	return t.repos.UpdateCurrency(ctx, companyId, employeeId, taskId, currency)
}

func (t *TaskDetail) GetTransferTaxGroupBySumUpId(ctx context.Context, sumUpIds []uint32) (map[uint32]decimal.Decimal, error) {
	list, err := t.repos.GetTransferTaxGroupBySumUpId(ctx, sumUpIds)
	if err != nil {
		return nil, err
	}
	res := map[uint32]decimal.Decimal{}
	for _, id := range sumUpIds {
		res[id] = decimal.NewFromInt(0)
	}
	for _, item := range list {
		sumUpId := uint32(item.SumUpId.Int32)
		if item.Tax.Valid {
			res[sumUpId] = res[sumUpId].Add(item.Tax.Decimal)
		}
	}
	return res, nil
}
func (t *TaskDetail) GetNotTransferTaxTaskList(ctx context.Context, sumUpIds []uint32) ([]*web_esop2.ForeignExchangeTaskDetail, error) {
	return t.repos.GetNotTransferTaxTaskList(ctx, sumUpIds)
}

func (t *TaskDetail) GetTaskIdListByQuery(ctx context.Context, query *dto.TaskDetailQuery) ([]uint32, error) {
	return t.repos.GetTaskIdList(ctx, query)
}

func (t *TaskDetail) FetchByQuery(ctx context.Context, query *dto.TaskDetailQuery) ([]*web_esop2.ForeignExchangeTaskDetail, int64, error) {
	return t.repos.FetchTaskDetails(ctx, query)
}
func (t *TaskDetail) FetchByBeginTimeRangeWithOutDecrypt(ctx context.Context, company *dto.Company, startDate, endDate string, fields []string) ([]*dto.TaskDetail, error) {
	queryCond := &dto.TaskDetailQuery{
		CompanyId:      proto.Uint32(uint32(company.Id)),
		BeginDateStart: &startDate,
		BeginDateEnd:   &endDate,
		MarketType:     int(company.MarketType),
	}
	list, _, err := t.repos.FetchTaskDetailsWithOutDecrypt(ctx, queryCond, fields)
	if err != nil {
		return nil, err
	}
	res := make([]*dto.TaskDetail, 0, len(list))
	for _, item := range list {
		res = append(res, t.MakeDto(item))
	}
	return res, nil
}
func (t *TaskDetail) FetchByUniqueIdWithOutDecrypt(ctx context.Context, company *dto.Company, taskType string, uniqueIdList []string, fields []string) ([]*dto.TaskDetail, error) {
	queryCond := &dto.TaskDetailQuery{
		CompanyId:    proto.Uint32(uint32(company.Id)),
		UniqueIdList: uniqueIdList,
		Type:         &taskType,
	}
	list, _, err := t.repos.FetchTaskDetailsWithOutDecrypt(ctx, queryCond, fields)
	if err != nil {
		return nil, err
	}
	res := make([]*dto.TaskDetail, 0, len(list))
	for _, item := range list {
		res = append(res, t.MakeDto(item))
	}
	return res, nil
}

func (t *TaskDetail) FetchByFinishTimeRangeWithOutDecrypt(ctx context.Context, company *dto.Company, startDate, endDate string, fields []string) ([]*dto.TaskDetail, error) {
	queryCond := &dto.TaskDetailQuery{
		CompanyId:       proto.Uint32(uint32(company.Id)),
		FinishDateStart: &startDate,
		FinishDateEnd:   &endDate,
		MarketType:      int(company.MarketType),
	}
	list, _, err := t.repos.FetchTaskDetailsWithOutDecrypt(ctx, queryCond, fields)
	if err != nil {
		return nil, err
	}
	res := make([]*dto.TaskDetail, 0, len(list))
	for _, item := range list {
		res = append(res, t.MakeDto(item))
	}
	return res, nil
}

func (t *TaskDetail) GetTaskDetailSum(ctx context.Context, query *dto.TaskDetailQuery) (dto.TaskDetailStatusStatisticalMap, error) {
	list, err := t.repos.FetchTaskDetailSumList(ctx, query)
	if err != nil {
		return dto.TaskDetailStatusStatisticalMap{}, err
	}
	result := make(map[string]decimal.Decimal)
	for _, statistical := range list {
		result[statistical.Status] = statistical.Total
	}
	var statusTotalMal dto.TaskDetailStatusStatisticalMap
	defaultDecimal := decimal.NewFromInt(0)
	if val, ok := result[enum.TaskDetailStatusWaiting]; ok {
		statusTotalMal.WAITING = val
	} else {
		statusTotalMal.WAITING = defaultDecimal
	}
	if val, ok := result[enum.TaskDetailStatusUnSubmit]; ok {
		statusTotalMal.UNSUBMIT = val
	} else {
		statusTotalMal.UNSUBMIT = defaultDecimal
	}
	if val, ok := result[enum.TaskDetailStatusPreSubmit]; ok {
		statusTotalMal.PRESUBMIT = val
	} else {
		statusTotalMal.PRESUBMIT = defaultDecimal
	}
	if val, ok := result[enum.TaskDetailStatusPending]; ok {
		statusTotalMal.PENDING = val
	} else {
		statusTotalMal.PENDING = defaultDecimal
	}
	if val, ok := result[enum.TaskDetailStatusSuccess]; ok {
		statusTotalMal.SUCCESS = val
	} else {
		statusTotalMal.SUCCESS = defaultDecimal
	}
	if val, ok := result[enum.TaskDetailStatusFail]; ok {
		statusTotalMal.FAIL = val
	} else {
		statusTotalMal.FAIL = defaultDecimal
	}
	return statusTotalMal, err
}

func (t *TaskDetail) GetListByBatchId(ctx context.Context, batchId uint32) (taskList []*dto.TaskDetail, err error) {
	dbTaskList, err := repos.ForeignExchangeTaskDetailRepo.GetListByBatchId(ctx, batchId, nil)
	if err != nil {
		return
	}
	taskList = make([]*dto.TaskDetail, 0, len(dbTaskList))

	for _, item := range dbTaskList {
		taskList = append(taskList, t.MakeDto(item))
	}
	return
}

func (t *TaskDetail) GetTaskIdListByGrantIds(ctx context.Context, companyId uint32, grantIds []uint32) ([]uint32, error) {
	return t.repos.GetTaskIdList(ctx, &dto.TaskDetailQuery{
		CompanyId: proto.Uint32(companyId),
		GrantIds:  grantIds,
		Status:    proto.String("SUCCESS"),
	})
}
