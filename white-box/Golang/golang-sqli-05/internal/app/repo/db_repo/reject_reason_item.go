package db_repo

import (
	"gitlab.futunn.com/calibs/go_common_biz/libs/errorx"
	"gitlab.futunn.com/calibs/go_common_biz/libs/log_reporter"

	"gitlab.futunn.com/web-canada-team/services/ca_open_account_service/internal/app/repo/db_model/open_account"
)

func (rc *Repo) GetRejectionReasons(stage string, action string) ([]open_account.RejectionReason, error) {

	var reasons []open_account.RejectionReason
	// 当前版本的gorm不支持json查询，只能模糊查询。表记录数量极少，模糊查询也无影响
	err := rc.db.Where("stages like ?", "%\""+stage+"\"%").Where("actions like ?", "%\""+action+"\"%").Where("enable", 1).Order("sort asc").Find(&reasons).Error

	if err != nil {
		log_reporter.LogErrorAndAlert(rc.ctx, &log_reporter.Item{Msg: "GetRejectionReasons db error", Err: err})
		return nil, errorx.DBError
	}

	return reasons, nil
}
