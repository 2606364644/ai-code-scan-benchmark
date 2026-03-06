package customize_field

import (
	context "context"

	proto "github.com/golang/protobuf/proto"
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
