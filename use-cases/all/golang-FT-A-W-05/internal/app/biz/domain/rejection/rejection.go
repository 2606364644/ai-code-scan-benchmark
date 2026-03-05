package rejection

import (
	"context"

	"gitlab.futunn.com/web-canada-team/services/ca_open_account_service/internal/app/repo/db_model/open_account"
	"gitlab.futunn.com/web-canada-team/services/ca_open_account_service/internal/app/repo/db_repo"
)

type Rejection struct {
	ctx  context.Context
	repo *db_repo.Repo
}

func (rc *Rejection) GetRejectionReasons(stage string, action string) ([]open_account.RejectionReason, error) {
	return rc.repo.GetRejectionReasons(stage, action)
}
