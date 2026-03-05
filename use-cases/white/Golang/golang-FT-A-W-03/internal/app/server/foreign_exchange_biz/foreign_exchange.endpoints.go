

package foreign_exchange_biz

import (
	context "context"

	endpoint "github.com/go-kit/kit/endpoint"
	proto "github.com/golang/protobuf/proto"
	pb "gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/pb/foreign_exchange_biz_pb"
	service "gitlab.futunn.com/esop-micro/foreign-exchange-biz-svr/internal/app/service/foreign_exchange_biz"
	_ "gitlab.futunn.com/golang/srpc"
	_ "gitlab.futunn.com/golang/srpc/web"
	_ "gitlab.futunn.com/infra/template/protoc-gen-validate/validate"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

func genFutu5ListSumEndpoint(service service.ForeignExchangeService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.Futu5ListSumReq)
		rsp := &pb.Futu5ListSumRsp{}
		err = service.Futu5ListSum(ctx, req, rsp)
		return rsp, err
	}
}
