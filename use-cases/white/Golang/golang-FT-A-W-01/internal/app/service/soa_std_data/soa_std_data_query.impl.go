package soa_std_data

import (
	"context"

	pb "github.com/css_group/soa_std_data_query/internal/app/pb/soa_std_data_pb"
	"github.com/css_group/soa_std_data_query/internal/app/service/handler"
	proto "github.com/golang/protobuf/proto"
	_ "github.com/golang/srpc"
	"github.com/infra/frpc/pkg/errors"
	"github.com/infra/frpc/pkg/log"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

type soaStdDataQueryImpl struct{}

var (
	GStdDbName                  = "std_data_mng"
	GTblTradeDetail             = "trade_detail"
	GTblFlowSummary             = "flow_summary"
	GTblUserLedgerPortfolio     = "user_ledger_portfolio"
	GTblUserLedgerCash          = "user_ledger_cash"
	GTblUserSettlementPortfolio = "user_settlement_portfolio"
	GTblUserSettlementCash      = "user_settlement_cash"
)

var (
	GTblDailyInterest                    = "daily_interest"
	GTblDailySecuritiesBorrowingInterest = "daily_securities_borrowing_interest"
	GTblDailySecurityPortfolioFee        = "daily_security_portfolio_fee"
	GTblFlowFee                          = "flow_fee"
)

const marketCutOffProcessType = 3

func (e soaStdDataQueryImpl) QueryTableInstanceChecksum(ctx context.Context, request *pb.TableInstanceChecksumReq,
	response *pb.TableInstanceChecksumRsp) error {
	log.Infof(ctx, "QueryTableInstanceChecksum request %v", request)

	handler, err := handler.NewQueryTableInstanceChecksumHandler()
	if err != nil {
		return errors.WithMessagef(err, "NewQueryTableInstanceChecksumHandler failed")
	}

	err = handler.QueryTableInstanceChecksum(ctx, request, response)
	if err != nil {
		log.Errorf(ctx, "QueryTableInstanceChecksum failed, err: %v", err)
		return errors.Wrap(err, "QueryTableInstanceChecksum failed")
	}
	return nil
}
