package business

import (
	"context"

	"gitlab.futunn.com/esop-golang/middleware"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/enum"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/logic/sum_up"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/logic/task"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/model/dto"
	pb "gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/pb/foreign_exchange_biz_pb"
	"gitlab.futunn.com/infra/frpc/pkg/log"
)

type Futu5Bus struct {
	SumUpListLogic *sum_up.SumUpListLogic
	TaskListLogic  *task.ListLogic
}

func (b *Futu5Bus) Fut5TaskListSum(ctx context.Context, request *pb.Futu5ListSumReq, response *pb.Futu5ListSumRsp) (err error) {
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
	params := &dto.Futu5TaskListReq{
		CompanyId:      &companyId,
		Uid:            uid,
		Status:         status,
		BeginDateStart: request.CreateStartTime,
		BeginDateEnd:   request.CreateEndTime,
		Type:           request.Type,
		PageInfo:       pageInfo,
	}
	statistical, err := b.SumUpListLogic.Futu5TaskListSum(ctx, params)
	if err != nil {
		log.Warn(ctx, "Futu5TaskListSumError", log.Any("statistical", statistical), log.ErrorField(err))
		return
	}
	response.UNSUBMIT = &statistical.Unsubmit
	response.PENDING = &statistical.Pending
	response.SUCCESS = &statistical.Success
	response.SuccessTaxCny = &statistical.SuccessTaxCny
	response.SystemCalcMoneyCny = &statistical.SystemCalcMoneyCny
	return
}
