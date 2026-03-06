package business

import (
	"context"
	"math"

	"github.com/esop-golang/middleware"
	"github.com/esop-micro/foreign-exchange-biz-svr/internal/app/enum"
	"github.com/esop-micro/foreign-exchange-biz-svr/internal/app/helper/logger"
	"github.com/esop-micro/foreign-exchange-biz-svr/internal/app/logic/sum_up"
	"github.com/esop-micro/foreign-exchange-biz-svr/internal/app/logic/task"
	"github.com/esop-micro/foreign-exchange-biz-svr/internal/app/model/dto"
	pb "github.com/esop-micro/foreign-exchange-biz-svr/internal/app/pb/foreign_exchange_biz_pb"
	"github.com/infra/frpc/pkg/log"
	"github.com/jinzhu/copier"
)

type Github5Bus struct {
	SumUpListLogic *sum_up.SumUpListLogic
	TaskListLogic  *task.ListLogic
}

func (b *Github5Bus) Fut5TaskList(ctx context.Context, request *pb.Github5ListReq, response *pb.Github5ListRsp) (err error) {
	companyId := uint32(middleware.GetCompanyIdFromCtx(ctx))
	uid := middleware.GetNnIdFromCtx(ctx)
	pageInfo := dto.NewPageInfo(request.GetPageNum(), request.GetPageSize(), true)
	status := request.Status
	if len(request.Status) == 0 {
		status = []string{
			enum.TaskDetailStatusUnSubmit,
			enum.TaskDetailStatusPreSubmit,
			enum.TaskDetailStatusPending,
			enum.TaskDetailStatusSuccess,
		}
	}
	params := &dto.Github5TaskListReq{
		CompanyId:      &companyId,
		Uid:            uid,
		Status:         status,
		BeginDateStart: request.CreateStartTime,
		BeginDateEnd:   request.CreateEndTime,
		Type:           request.Type,
		PageInfo:       pageInfo,
	}
	taskList, total64, err := b.TaskListLogic.Github5TaskList(ctx, params)
	if err != nil {
		return
	}
	total := int32(total64)
	response.TotalCount = &total
	pageSize := int32(params.PageInfo.GetPageSize())
	response.PageSize = &pageSize
	PageNum := int32(params.PageInfo.GetPageNum())
	response.PageNum = &PageNum
	totalPage := int32(math.Ceil(float64(total) / float64(pageSize)))
	if totalPage == 0 {
		totalPage = 1
	}
	response.TotalPage = &totalPage
	pageCount := total - ((PageNum - 1) * pageSize)
	response.PageCount = &pageCount
	if err = copier.Copy(&response.List, &taskList); err != nil {
		logger.ReportErr(ctx, "Fut5TaskListCopyError", log.Any("list", taskList), log.ErrorField(err))
		return
	}
	return
}

func (b *Github5Bus) Fut5TaskListSum(ctx context.Context, request *pb.Github5ListSumReq, response *pb.Github5ListSumRsp) (err error) {
	companyId := uint32(middleware.GetCompanyIdFromCtx(ctx))
	uid := middleware.GetNnIdFromCtx(ctx)
	pageInfo := dto.NewPageInfo(0, 0, false)
	status := request.Status
	if len(request.Status) == 0 {
		status = []string{
			enum.TaskDetailStatusUnSubmit,
			enum.TaskDetailStatusPreSubmit,
			enum.TaskDetailStatusPending,
			enum.TaskDetailStatusSuccess,
		}
	}
	params := &dto.Github5TaskListReq{
		CompanyId:      &companyId,
		Uid:            uid,
		Status:         status,
		BeginDateStart: request.CreateStartTime,
		BeginDateEnd:   request.CreateEndTime,
		Type:           request.Type,
		PageInfo:       pageInfo,
	}
	statistical, err := b.SumUpListLogic.Github5TaskListSum(ctx, params)
	if err != nil {
		log.Warn(ctx, "Github5TaskListSumError", log.Any("statistical", statistical), log.ErrorField(err))
		return
	}
	response.UNSUBMIT = &statistical.Unsubmit
	response.PENDING = &statistical.Pending
	response.SUCCESS = &statistical.Success
	response.SuccessTaxCny = &statistical.SuccessTaxCny
	response.SystemCalcMoneyCny = &statistical.SystemCalcMoneyCny
	return
}
