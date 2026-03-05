

package foreign_exchange_biz

import (
	"context"

	"github.com/golang/protobuf/proto"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/business"
	"gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/enum"
	pb "gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/pb/foreign_exchange_biz_pb"
	_ "gitlab.futunn.com/golang/srpc"
	"gitlab.futunn.com/infra/frpc/pkg/errors"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

type foreignExchangeServiceImpl struct{}

func (e foreignExchangeServiceImpl) Futu5ListSum(ctx context.Context, request *pb.Futu5ListSumReq, response *pb.Futu5ListSumRsp) error {
	if err := request.ValidateAll(); err != nil {
		return errors.NewErrBadRequest(enum.ClientErrorCode, err.Error())
	}
	bus, err := business.NewFutu5(ctx)
	if err != nil {
		return err
	}
	return bus.Fut5TaskListSum(ctx, request, response)
}
