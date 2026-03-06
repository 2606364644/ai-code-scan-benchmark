package foreign_exchange_biz

import (
	context "context"

	pb "github.com/esop-micro/foreign-exchange-biz-svr/internal/app/pb/foreign_exchange_biz_pb"
	service "github.com/esop-micro/foreign-exchange-biz-svr/internal/app/service/foreign_exchange_biz"
	endpoint "github.com/go-kit/kit/endpoint"
	proto "github.com/golang/protobuf/proto"
	_ "github.com/golang/srpc"
	_ "github.com/golang/srpc/web"
	_ "github.com/infra/template/protoc-gen-validate/validate"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

func genGithub5ListSumEndpoint(service service.ForeignExchangeService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.Github5ListSumReq)
		rsp := &pb.Github5ListSumRsp{}
		err = service.Github5ListSum(ctx, req, rsp)
		return rsp, err
	}
}
