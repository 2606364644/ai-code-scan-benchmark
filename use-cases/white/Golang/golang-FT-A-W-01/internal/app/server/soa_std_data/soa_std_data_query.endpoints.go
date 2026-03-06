package soa_std_data

import (
	context "context"

	pb "github.com/css_group/soa_std_data_query/internal/app/pb/soa_std_data_pb"
	service "github.com/css_group/soa_std_data_query/internal/app/service/soa_std_data"
	endpoint "github.com/go-kit/kit/endpoint"
	proto "github.com/golang/protobuf/proto"
	_ "github.com/golang/srpc"
	chain "github.com/infra/frpc/pkg/middleware/chain"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

type SoaStdDataQueryEndpoint struct {
	QueryTableInstanceChecksumEndpoint endpoint.Endpoint
}

func NewSoaStdDataQueryEndpoint(svc service.SoaStdDataQuery) SoaStdDataQueryEndpoint {
	var queryTableInstanceChecksumEndpoint endpoint.Endpoint
	queryTableInstanceChecksumEndpoint = genQueryTableInstanceChecksumEndpoint(svc)
	queryTableInstanceChecksumEndpoint = chain.ServerFilterChain(queryTableInstanceChecksumEndpoint)

	return SoaStdDataQueryEndpoint{
		QueryTableInstanceChecksumEndpoint: queryTableInstanceChecksumEndpoint,
	}
}

func (s SoaStdDataQueryEndpoint) QueryTableInstanceChecksum(ctx context.Context, request *pb.TableInstanceChecksumReq, response *pb.TableInstanceChecksumRsp) error {
	rsp, err := s.QueryTableInstanceChecksumEndpoint(ctx, request)
	*response = *(rsp.(*pb.TableInstanceChecksumRsp))
	return err
}

func genQueryTableInstanceChecksumEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TableInstanceChecksumReq)
		rsp := &pb.TableInstanceChecksumRsp{}
		err = service.QueryTableInstanceChecksum(ctx, req, rsp)
		return rsp, err
	}
}
