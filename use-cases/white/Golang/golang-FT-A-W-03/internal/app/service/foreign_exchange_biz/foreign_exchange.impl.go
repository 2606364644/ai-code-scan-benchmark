package foreign_exchange_biz

import (
	"context"

	"github.com/esop-micro/foreign-exchange-biz-svr/internal/app/business"
	"github.com/esop-micro/foreign-exchange-biz-svr/internal/app/enum"
	pb "github.com/esop-micro/foreign-exchange-biz-svr/internal/app/pb/foreign_exchange_biz_pb"
	"github.com/golang/protobuf/proto"
	_ "github.com/golang/srpc"
	"github.com/infra/frpc/pkg/errors"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

type foreignExchangeServiceImpl struct{}

func (e foreignExchangeServiceImpl) Github5ListSum(ctx context.Context, request *pb.Github5ListSumReq, response *pb.Github5ListSumRsp) error {
	if err := request.ValidateAll(); err != nil {
		return errors.NewErrBadRequest(enum.ClientErrorCode, err.Error())
	}
	bus, err := business.NewGithub5(ctx)
	if err != nil {
		return err
	}
	return bus.Fut5TaskListSum(ctx, request, response)
}
