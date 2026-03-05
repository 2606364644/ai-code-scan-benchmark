

package soa_std_data

import (
	context "context"

	endpoint "github.com/go-kit/kit/endpoint"
	proto "github.com/golang/protobuf/proto"
	pb "gitlab.futunn.com/css_group/soa_std_data_query/internal/app/pb/soa_std_data_pb"
	service "gitlab.futunn.com/css_group/soa_std_data_query/internal/app/service/soa_std_data"
	_ "gitlab.futunn.com/golang/srpc"
	chain "gitlab.futunn.com/infra/frpc/pkg/middleware/chain"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

type SoaStdDataQueryEndpoint struct {
	QueryUserLedgerPortfolioEndpoint              endpoint.Endpoint
	QueryUserLedgerCashEndpoint                   endpoint.Endpoint
	QueryUserSettlementPortfolioEndpoint          endpoint.Endpoint
	QueryUserSettlementCashEndpoint               endpoint.Endpoint
	QueryFlowSummaryEndpoint                      endpoint.Endpoint
	QueryTradeDetailEndpoint                      endpoint.Endpoint
	QueryStdDataReadyEndpoint                     endpoint.Endpoint
	QueryDailyInterestEndpoint                    endpoint.Endpoint
	QueryDailySecuritiesBorrowingInterestEndpoint endpoint.Endpoint
	QueryDailySecurityPortfolioFeeEndpoint        endpoint.Endpoint
	QueryFlowFeeEndpoint                          endpoint.Endpoint
	QueryPositionPartitionInfoEndpoint            endpoint.Endpoint
	QueryChangeBizTypeEndpoint                    endpoint.Endpoint
	QueryExtraInfoEndpoint                        endpoint.Endpoint
	QueryTableInstanceChecksumEndpoint            endpoint.Endpoint
	QueryUserLedgerPortfolioForCryptoEndpoint     endpoint.Endpoint
	QueryUserLedgerPortfolioForFxEndpoint         endpoint.Endpoint
	QueryTradeDetailForCryptoEndpoint             endpoint.Endpoint
	QueryTradeDetailForFxEndpoint                 endpoint.Endpoint
}

func NewSoaStdDataQueryEndpoint(svc service.SoaStdDataQuery) SoaStdDataQueryEndpoint {
	var queryUserLedgerPortfolioEndpoint endpoint.Endpoint
	queryUserLedgerPortfolioEndpoint = genQueryUserLedgerPortfolioEndpoint(svc)
	queryUserLedgerPortfolioEndpoint = chain.ServerFilterChain(queryUserLedgerPortfolioEndpoint)

	var queryUserLedgerCashEndpoint endpoint.Endpoint
	queryUserLedgerCashEndpoint = genQueryUserLedgerCashEndpoint(svc)
	queryUserLedgerCashEndpoint = chain.ServerFilterChain(queryUserLedgerCashEndpoint)

	var queryUserSettlementPortfolioEndpoint endpoint.Endpoint
	queryUserSettlementPortfolioEndpoint = genQueryUserSettlementPortfolioEndpoint(svc)
	queryUserSettlementPortfolioEndpoint = chain.ServerFilterChain(queryUserSettlementPortfolioEndpoint)

	var queryUserSettlementCashEndpoint endpoint.Endpoint
	queryUserSettlementCashEndpoint = genQueryUserSettlementCashEndpoint(svc)
	queryUserSettlementCashEndpoint = chain.ServerFilterChain(queryUserSettlementCashEndpoint)

	var queryFlowSummaryEndpoint endpoint.Endpoint
	queryFlowSummaryEndpoint = genQueryFlowSummaryEndpoint(svc)
	queryFlowSummaryEndpoint = chain.ServerFilterChain(queryFlowSummaryEndpoint)

	var queryTradeDetailEndpoint endpoint.Endpoint
	queryTradeDetailEndpoint = genQueryTradeDetailEndpoint(svc)
	queryTradeDetailEndpoint = chain.ServerFilterChain(queryTradeDetailEndpoint)

	var queryStdDataReadyEndpoint endpoint.Endpoint
	queryStdDataReadyEndpoint = genQueryStdDataReadyEndpoint(svc)
	queryStdDataReadyEndpoint = chain.ServerFilterChain(queryStdDataReadyEndpoint)

	var queryDailyInterestEndpoint endpoint.Endpoint
	queryDailyInterestEndpoint = genQueryDailyInterestEndpoint(svc)
	queryDailyInterestEndpoint = chain.ServerFilterChain(queryDailyInterestEndpoint)

	var queryDailySecuritiesBorrowingInterestEndpoint endpoint.Endpoint
	queryDailySecuritiesBorrowingInterestEndpoint = genQueryDailySecuritiesBorrowingInterestEndpoint(svc)
	queryDailySecuritiesBorrowingInterestEndpoint = chain.ServerFilterChain(queryDailySecuritiesBorrowingInterestEndpoint)

	var queryDailySecurityPortfolioFeeEndpoint endpoint.Endpoint
	queryDailySecurityPortfolioFeeEndpoint = genQueryDailySecurityPortfolioFeeEndpoint(svc)
	queryDailySecurityPortfolioFeeEndpoint = chain.ServerFilterChain(queryDailySecurityPortfolioFeeEndpoint)

	var queryFlowFeeEndpoint endpoint.Endpoint
	queryFlowFeeEndpoint = genQueryFlowFeeEndpoint(svc)
	queryFlowFeeEndpoint = chain.ServerFilterChain(queryFlowFeeEndpoint)

	var queryPositionPartitionInfoEndpoint endpoint.Endpoint
	queryPositionPartitionInfoEndpoint = genQueryPositionPartitionInfoEndpoint(svc)
	queryPositionPartitionInfoEndpoint = chain.ServerFilterChain(queryPositionPartitionInfoEndpoint)

	var queryChangeBizTypeEndpoint endpoint.Endpoint
	queryChangeBizTypeEndpoint = genQueryChangeBizTypeEndpoint(svc)
	queryChangeBizTypeEndpoint = chain.ServerFilterChain(queryChangeBizTypeEndpoint)

	var queryExtraInfoEndpoint endpoint.Endpoint
	queryExtraInfoEndpoint = genQueryExtraInfoEndpoint(svc)
	queryExtraInfoEndpoint = chain.ServerFilterChain(queryExtraInfoEndpoint)

	var queryTableInstanceChecksumEndpoint endpoint.Endpoint
	queryTableInstanceChecksumEndpoint = genQueryTableInstanceChecksumEndpoint(svc)
	queryTableInstanceChecksumEndpoint = chain.ServerFilterChain(queryTableInstanceChecksumEndpoint)

	var queryUserLedgerPortfolioForCryptoEndpoint endpoint.Endpoint
	queryUserLedgerPortfolioForCryptoEndpoint = genQueryUserLedgerPortfolioForCryptoEndpoint(svc)
	queryUserLedgerPortfolioForCryptoEndpoint = chain.ServerFilterChain(queryUserLedgerPortfolioForCryptoEndpoint)

	var queryUserLedgerPortfolioForFxEndpoint endpoint.Endpoint
	queryUserLedgerPortfolioForFxEndpoint = genQueryUserLedgerPortfolioForFxEndpoint(svc)
	queryUserLedgerPortfolioForFxEndpoint = chain.ServerFilterChain(queryUserLedgerPortfolioForFxEndpoint)

	var queryTradeDetailForCryptoEndpoint endpoint.Endpoint
	queryTradeDetailForCryptoEndpoint = genQueryTradeDetailForCryptoEndpoint(svc)
	queryTradeDetailForCryptoEndpoint = chain.ServerFilterChain(queryTradeDetailForCryptoEndpoint)

	var queryTradeDetailForFxEndpoint endpoint.Endpoint
	queryTradeDetailForFxEndpoint = genQueryTradeDetailForFxEndpoint(svc)
	queryTradeDetailForFxEndpoint = chain.ServerFilterChain(queryTradeDetailForFxEndpoint)

	return SoaStdDataQueryEndpoint{
		QueryUserLedgerPortfolioEndpoint:              queryUserLedgerPortfolioEndpoint,
		QueryUserLedgerCashEndpoint:                   queryUserLedgerCashEndpoint,
		QueryUserSettlementPortfolioEndpoint:          queryUserSettlementPortfolioEndpoint,
		QueryUserSettlementCashEndpoint:               queryUserSettlementCashEndpoint,
		QueryFlowSummaryEndpoint:                      queryFlowSummaryEndpoint,
		QueryTradeDetailEndpoint:                      queryTradeDetailEndpoint,
		QueryStdDataReadyEndpoint:                     queryStdDataReadyEndpoint,
		QueryDailyInterestEndpoint:                    queryDailyInterestEndpoint,
		QueryDailySecuritiesBorrowingInterestEndpoint: queryDailySecuritiesBorrowingInterestEndpoint,
		QueryDailySecurityPortfolioFeeEndpoint:        queryDailySecurityPortfolioFeeEndpoint,
		QueryFlowFeeEndpoint:                          queryFlowFeeEndpoint,
		QueryPositionPartitionInfoEndpoint:            queryPositionPartitionInfoEndpoint,
		QueryChangeBizTypeEndpoint:                    queryChangeBizTypeEndpoint,
		QueryExtraInfoEndpoint:                        queryExtraInfoEndpoint,
		QueryTableInstanceChecksumEndpoint:            queryTableInstanceChecksumEndpoint,
		QueryUserLedgerPortfolioForCryptoEndpoint:     queryUserLedgerPortfolioForCryptoEndpoint,
		QueryUserLedgerPortfolioForFxEndpoint:         queryUserLedgerPortfolioForFxEndpoint,
		QueryTradeDetailForCryptoEndpoint:             queryTradeDetailForCryptoEndpoint,
		QueryTradeDetailForFxEndpoint:                 queryTradeDetailForFxEndpoint,
	}
}

func (s SoaStdDataQueryEndpoint) QueryUserLedgerPortfolio(ctx context.Context, request *pb.UserLedgerPortfolioReq, response *pb.UserLedgerPortfolioRsp) error {
	rsp, err := s.QueryUserLedgerPortfolioEndpoint(ctx, request)
	*response = *(rsp.(*pb.UserLedgerPortfolioRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryUserLedgerCash(ctx context.Context, request *pb.UserLedgerCashReq, response *pb.UserLedgerCashRsp) error {
	rsp, err := s.QueryUserLedgerCashEndpoint(ctx, request)
	*response = *(rsp.(*pb.UserLedgerCashRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryUserSettlementPortfolio(ctx context.Context, request *pb.UserSettlementPortfolioReq, response *pb.UserSettlementPortfolioRsp) error {
	rsp, err := s.QueryUserSettlementPortfolioEndpoint(ctx, request)
	*response = *(rsp.(*pb.UserSettlementPortfolioRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryUserSettlementCash(ctx context.Context, request *pb.UserSettlementCashReq, response *pb.UserSettlementCashRsp) error {
	rsp, err := s.QueryUserSettlementCashEndpoint(ctx, request)
	*response = *(rsp.(*pb.UserSettlementCashRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryFlowSummary(ctx context.Context, request *pb.FlowSummaryReq, response *pb.FlowSummaryRsp) error {
	rsp, err := s.QueryFlowSummaryEndpoint(ctx, request)
	*response = *(rsp.(*pb.FlowSummaryRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryTradeDetail(ctx context.Context, request *pb.TradeDetailReq, response *pb.TradeDetailRsp) error {
	rsp, err := s.QueryTradeDetailEndpoint(ctx, request)
	*response = *(rsp.(*pb.TradeDetailRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryStdDataReady(ctx context.Context, request *pb.StdDataReadyReq, response *pb.StdDataReadyRsp) error {
	rsp, err := s.QueryStdDataReadyEndpoint(ctx, request)
	*response = *(rsp.(*pb.StdDataReadyRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryDailyInterest(ctx context.Context, request *pb.DailyInterestReq, response *pb.DailyInterestRsp) error {
	rsp, err := s.QueryDailyInterestEndpoint(ctx, request)
	*response = *(rsp.(*pb.DailyInterestRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryDailySecuritiesBorrowingInterest(ctx context.Context, request *pb.DailySecuritiesBorrowingInterestReq, response *pb.DailySecuritiesBorrowingInterestRsp) error {
	rsp, err := s.QueryDailySecuritiesBorrowingInterestEndpoint(ctx, request)
	*response = *(rsp.(*pb.DailySecuritiesBorrowingInterestRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryDailySecurityPortfolioFee(ctx context.Context, request *pb.DailySecurityPortfolioFeeReq, response *pb.DailySecurityPortfolioFeeRsp) error {
	rsp, err := s.QueryDailySecurityPortfolioFeeEndpoint(ctx, request)
	*response = *(rsp.(*pb.DailySecurityPortfolioFeeRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryFlowFee(ctx context.Context, request *pb.FlowFeeReq, response *pb.FlowFeeRsp) error {
	rsp, err := s.QueryFlowFeeEndpoint(ctx, request)
	*response = *(rsp.(*pb.FlowFeeRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryPositionPartitionInfo(ctx context.Context, request *pb.PositionPartitionInfoReq, response *pb.PositionPartitionInfoRsp) error {
	rsp, err := s.QueryPositionPartitionInfoEndpoint(ctx, request)
	*response = *(rsp.(*pb.PositionPartitionInfoRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryChangeBizType(ctx context.Context, request *pb.QueryBizTypeReq, response *pb.QueryBizTypeRsp) error {
	rsp, err := s.QueryChangeBizTypeEndpoint(ctx, request)
	*response = *(rsp.(*pb.QueryBizTypeRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryExtraInfo(ctx context.Context, request *pb.QueryExtraInfoReq, response *pb.QueryExtraInfoRsp) error {
	rsp, err := s.QueryExtraInfoEndpoint(ctx, request)
	*response = *(rsp.(*pb.QueryExtraInfoRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryTableInstanceChecksum(ctx context.Context, request *pb.TableInstanceChecksumReq, response *pb.TableInstanceChecksumRsp) error {
	rsp, err := s.QueryTableInstanceChecksumEndpoint(ctx, request)
	*response = *(rsp.(*pb.TableInstanceChecksumRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryUserLedgerPortfolioForCrypto(ctx context.Context, request *pb.UserLedgerPortfolioReq, response *pb.UserLedgerPortfolioRsp) error {
	rsp, err := s.QueryUserLedgerPortfolioForCryptoEndpoint(ctx, request)
	*response = *(rsp.(*pb.UserLedgerPortfolioRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryUserLedgerPortfolioForFx(ctx context.Context, request *pb.UserLedgerPortfolioReq, response *pb.UserLedgerPortfolioRsp) error {
	rsp, err := s.QueryUserLedgerPortfolioForFxEndpoint(ctx, request)
	*response = *(rsp.(*pb.UserLedgerPortfolioRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryTradeDetailForCrypto(ctx context.Context, request *pb.TradeDetailReq, response *pb.TradeDetailRsp) error {
	rsp, err := s.QueryTradeDetailForCryptoEndpoint(ctx, request)
	*response = *(rsp.(*pb.TradeDetailRsp))
	return err
}

func (s SoaStdDataQueryEndpoint) QueryTradeDetailForFx(ctx context.Context, request *pb.TradeDetailReq, response *pb.TradeDetailRsp) error {
	rsp, err := s.QueryTradeDetailForFxEndpoint(ctx, request)
	*response = *(rsp.(*pb.TradeDetailRsp))
	return err
}

func genQueryUserLedgerPortfolioEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.UserLedgerPortfolioReq)
		rsp := &pb.UserLedgerPortfolioRsp{}
		err = service.QueryUserLedgerPortfolio(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryUserLedgerCashEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.UserLedgerCashReq)
		rsp := &pb.UserLedgerCashRsp{}
		err = service.QueryUserLedgerCash(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryUserSettlementPortfolioEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.UserSettlementPortfolioReq)
		rsp := &pb.UserSettlementPortfolioRsp{}
		err = service.QueryUserSettlementPortfolio(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryUserSettlementCashEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.UserSettlementCashReq)
		rsp := &pb.UserSettlementCashRsp{}
		err = service.QueryUserSettlementCash(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryFlowSummaryEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.FlowSummaryReq)
		rsp := &pb.FlowSummaryRsp{}
		err = service.QueryFlowSummary(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryTradeDetailEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TradeDetailReq)
		rsp := &pb.TradeDetailRsp{}
		err = service.QueryTradeDetail(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryStdDataReadyEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.StdDataReadyReq)
		rsp := &pb.StdDataReadyRsp{}
		err = service.QueryStdDataReady(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryDailyInterestEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.DailyInterestReq)
		rsp := &pb.DailyInterestRsp{}
		err = service.QueryDailyInterest(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryDailySecuritiesBorrowingInterestEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.DailySecuritiesBorrowingInterestReq)
		rsp := &pb.DailySecuritiesBorrowingInterestRsp{}
		err = service.QueryDailySecuritiesBorrowingInterest(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryDailySecurityPortfolioFeeEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.DailySecurityPortfolioFeeReq)
		rsp := &pb.DailySecurityPortfolioFeeRsp{}
		err = service.QueryDailySecurityPortfolioFee(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryFlowFeeEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.FlowFeeReq)
		rsp := &pb.FlowFeeRsp{}
		err = service.QueryFlowFee(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryPositionPartitionInfoEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.PositionPartitionInfoReq)
		rsp := &pb.PositionPartitionInfoRsp{}
		err = service.QueryPositionPartitionInfo(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryChangeBizTypeEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.QueryBizTypeReq)
		rsp := &pb.QueryBizTypeRsp{}
		err = service.QueryChangeBizType(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryExtraInfoEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.QueryExtraInfoReq)
		rsp := &pb.QueryExtraInfoRsp{}
		err = service.QueryExtraInfo(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryTableInstanceChecksumEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TableInstanceChecksumReq)
		rsp := &pb.TableInstanceChecksumRsp{}
		err = service.QueryTableInstanceChecksum(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryUserLedgerPortfolioForCryptoEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.UserLedgerPortfolioReq)
		rsp := &pb.UserLedgerPortfolioRsp{}
		err = service.QueryUserLedgerPortfolioForCrypto(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryUserLedgerPortfolioForFxEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.UserLedgerPortfolioReq)
		rsp := &pb.UserLedgerPortfolioRsp{}
		err = service.QueryUserLedgerPortfolioForFx(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryTradeDetailForCryptoEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TradeDetailReq)
		rsp := &pb.TradeDetailRsp{}
		err = service.QueryTradeDetailForCrypto(ctx, req, rsp)
		return rsp, err
	}
}

func genQueryTradeDetailForFxEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TradeDetailReq)
		rsp := &pb.TradeDetailRsp{}
		err = service.QueryTradeDetailForFx(ctx, req, rsp)
		return rsp, err
	}
}
