package open_account_cs

import (
	"context"

	pb "github.com/artifact-go/ca_open_account_service_cs/pb/openaccountcs"
	_ "github.com/artifact-go/common/individual_form/individualform"
	"github.com/golang/protobuf/proto"
	_ "github.com/golang/srpc"

	"github.com/web-canada-team/services/ca_open_account_service/internal/app/biz/domain/rejection"
	"github.com/web-canada-team/services/ca_open_account_service/internal/app/biz/logic/logic_open_account_cs"
	"github.com/web-canada-team/services/ca_open_account_service/internal/app/repo/db_repo"
)

const _ = proto.ProtoPackageIsVersion3

type openAccountCsServiceImpl struct{}

func (e openAccountCsServiceImpl) GetCommonOperationReason(ctx context.Context, request *pb.GetCommonOperationReasonReq, response *pb.GetCommonOperationReasonRsp) error {
	repo, newRepoErr := db_repo.NewRepo(ctx)
	if newRepoErr != nil {
		return newRepoErr
	}
	rejectionReasons, rejectionItems, reqErr := logic_open_account_cs.GetCommonOperationReason(ctx, request.GetStage(), request.GetAction(), rejection.New(ctx, repo))
	if reqErr != nil {
		return reqErr
	}
	response.SetRejectionReasons(rejectionReasons)
	response.SetRejectionItems(rejectionItems)
	return nil
}
