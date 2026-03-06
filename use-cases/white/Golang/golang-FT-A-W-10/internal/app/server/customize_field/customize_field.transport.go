package customize_field

import (
	context "context"

	proto "github.com/golang/protobuf/proto"
	"github.com/infra/frpc/pkg/client/registry"
	"github.com/infra/frpc/pkg/server/xrpc"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

func init() {
	registry.RegisterByProto(NewCustomizeFieldServiceTransport(NewCustomizeFieldServiceEndpoint(service.NewCustomizeFieldService())), pb.GenServiceDescriptor_51afc572c165efb4())
}

type customizeFieldService struct {
	test                     xrpc.Handler
	getCustomizeValuesByName xrpc.Handler
}

func NewCustomizeFieldServiceTransport(set CustomizeFieldServiceEndpoint) service.CustomizeFieldService {
	return &customizeFieldService{
		test:                     xrpc.NewXServer(set.TestEndpoint),
		getCustomizeValuesByName: xrpc.NewXServer(set.GetCustomizeValuesByNameEndpoint),
	}
}

func (e customizeFieldService) Test(ctx context.Context, request *pb.TestReq, response *pb.TestRsp) error {
	rsp, err := e.test.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TestRsp))
	}
	return err
}

func (e customizeFieldService) GetCustomizeValuesByName(ctx context.Context, request *pb.GetCustomizeValuesByNameReq, response *pb.GetCustomizeValuesByNameRsp) error {
	rsp, err := e.getCustomizeValuesByName.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.GetCustomizeValuesByNameRsp))
	}
	return err
}
