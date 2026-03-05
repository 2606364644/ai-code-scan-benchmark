

package customize_field

import (
	context "context"

	proto "github.com/golang/protobuf/proto"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/business/svr"
	pb "gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/pb/customize_field_pb"
	_ "gitlab.futunn.com/golang/srpc"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

type customizeFieldServiceImpl struct{}

func (e customizeFieldServiceImpl) GetCustomizeValuesByName(ctx context.Context, request *pb.GetCustomizeValuesByNameReq, response *pb.GetCustomizeValuesByNameRsp) error {
	bus, err := svr.NewCustomizeFieldDataBus(ctx)
	if err != nil {
		return err
	}
	return bus.GetCustomizeValuesByName(request, response)
}
