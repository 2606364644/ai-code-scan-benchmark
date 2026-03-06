package customize_field

import (
	context "context"

	pb "github.com/esop-micro/customize-field-svr/internal/app/pb/customize_field_pb"
	service "github.com/esop-micro/customize-field-svr/internal/app/service/customize_field"
	endpoint "github.com/go-kit/kit/endpoint"
	proto "github.com/golang/protobuf/proto"
	_ "github.com/golang/srpc"
	chain "github.com/infra/frpc/pkg/middleware/chain"
	_ "github.com/infra/template/protoc-gen-validate/validate"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

type CustomizeFieldServiceEndpoint struct {
	TestEndpoint                       endpoint.Endpoint
	GetCustomizeValuesByNameEndpoint   endpoint.Endpoint
}

func NewCustomizeFieldServiceEndpoint(svc service.CustomizeFieldService) CustomizeFieldServiceEndpoint {
	var testEndpoint endpoint.Endpoint
	testEndpoint = genTestEndpoint(svc)
	testEndpoint = chain.ServerFilterChain(testEndpoint)

	var getCustomizeValuesByNameEndpoint endpoint.Endpoint
	getCustomizeValuesByNameEndpoint = genGetCustomizeValuesByNameEndpoint(svc)
	getCustomizeValuesByNameEndpoint = chain.ServerFilterChain(getCustomizeValuesByNameEndpoint)

	return CustomizeFieldServiceEndpoint{
		TestEndpoint:                       testEndpoint,
		GetCustomizeValuesByNameEndpoint:   getCustomizeValuesByNameEndpoint
	}
}

func genGetCustomizeValuesByNameEndpoint(service service.CustomizeFieldService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.GetCustomizeValuesByNameReq)
		rsp := &pb.GetCustomizeValuesByNameRsp{}
		err = service.GetCustomizeValuesByName(ctx, req, rsp)
		return rsp, err
	}
}
