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
	QueryFlowFeeEndpoint       endpoint.Endpoint
	QueryChangeBizTypeEndpoint endpoint.Endpoint
}

func NewSoaStdDataQueryEndpoint(svc service.SoaStdDataQuery) SoaStdDataQueryEndpoint {
	var queryChangeBizTypeEndpoint endpoint.Endpoint
	queryChangeBizTypeEndpoint = genQueryChangeBizTypeEndpoint(svc)
	queryChangeBizTypeEndpoint = chain.ServerFilterChain(queryChangeBizTypeEndpoint)

	var queryFlowFeeEndpoint endpoint.Endpoint
	queryFlowFeeEndpoint = genQueryFlowFeeEndpoint(svc)
	queryFlowFeeEndpoint = chain.ServerFilterChain(queryFlowFeeEndpoint)

	return SoaStdDataQueryEndpoint{
		QueryFlowFeeEndpoint:       queryFlowFeeEndpoint,
		QueryChangeBizTypeEndpoint: queryChangeBizTypeEndpoint,
	}
}

func (s SoaStdDataQueryEndpoint) QueryFlowFee(ctx context.Context, request *pb.FlowFeeReq, response *pb.FlowFeeRsp) error {
	rsp, err := s.QueryFlowFeeEndpoint(ctx, request)
	*response = *(rsp.(*pb.FlowFeeRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryChangeBizType(ctx context.Context, request *pb.QueryBizTypeReq, response *pb.QueryBizTypeRsp) error {
	rsp, err := s.QueryChangeBizTypeEndpoint(ctx, request)
	*response = *(rsp.(*pb.QueryBizTypeRsp))
	return err
}

func genQueryChangeBizTypeEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.QueryBizTypeReq)
		rsp := &pb.QueryBizTypeRsp{}
		err = service.QueryChangeBizType(ctx, req, rsp)
		return rsp, err
	}
}

// genQueryFlowFeeEndpoint is to generate a warp endpoint
func genQueryFlowFeeEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.FlowFeeReq)
		rsp := &pb.FlowFeeRsp{}
		err = service.QueryFlowFee(ctx, req, rsp)
		return rsp, err
	}
}
