package repos

import (
	"fmt"

	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/errors"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/utils"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/model/db/ins_due_diligence"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/model/dto"
)

type NssTaskDetailRepos struct {
	*BaseRepos[*ins_due_diligence.NssTaskDetail]
}

func NewNssTaskDetailRepos(db *gorm.DB) *NssTaskDetailRepos {
	return &NssTaskDetailRepos{
		&BaseRepos[*ins_due_diligence.NssTaskDetail]{
			db: db,
		},
	}
}

func (r *NssTaskDetailRepos) GetDB(table string) *gorm.DB {
	return r.db.Model(&ins_due_diligence.NssTaskDetail{}).Table(table)
}

func (r *NssTaskDetailRepos) TableName(nssTaskId int64) string {
	return fmt.Sprintf("nss_task_detail_%d", nssTaskId%100)
}

func (r *NssTaskDetailRepos) First(table string, conditions map[string]interface{}) (nssTaskDetail *ins_due_diligence.NssTaskDetail, err error) {
	if err = r.GetDB(table).Scopes(r.AddQuery(conditions)).First(&nssTaskDetail).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return nssTaskDetail, nil
}

func (r *NssTaskDetailRepos) Query(cond *dto.NssTaskDetailListQuery) (detialList []*ins_due_diligence.NssTaskDetail, err error) {
	db := r.explainQueryCond(cond)
	if err = db.Find(&detialList).Error; err != nil {
		return nil, err
	}
	return detialList, nil
}

func (r *NssTaskDetailRepos) Count(cond *dto.NssTaskDetailListQuery) (total int64, err error) {
	db := r.explainQueryCond(cond)
	if err = db.Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

func (r *NssTaskDetailRepos) explainQueryCond(cond *dto.NssTaskDetailListQuery) *gorm.DB {
	db := r.GetDB(r.TableName(cond.NssTaskId))

	if cond.NssTaskId != 0 {
		db = db.Where("nss_task_id = ?", cond.NssTaskId)
	}
	if cond.IsMatched != "" {
		db = db.Where("is_matched = ?", cond.IsMatched)
	}
	if cond.MatchStatus != nil {
		db = db.Where("match_status IN (?)", cond.MatchStatus)
	}
	if cond.MatchType != nil {
		db = db.Where("match_type IN (?)", dto.GetMatchTypeCombinations(cond.MatchType))
	}
	if cond.MatchStrength != nil {
		db = db.Where("match_strength IN (?)", cond.MatchStrength)
	}
	if cond.ProfileStatus != nil {
		db = db.Where("profile_status IN (?)", cond.ProfileStatus)
	}

	if cond.SelectScope != nil {
		db = utils.ParseSelectCondition(db, cond.SelectScope, "id")
	}
	if cond.PageNum > 0 && cond.PageSize > 0 {
		db = db.Limit(int(cond.PageSize)).Offset(int(cond.PageSize * (cond.PageNum - 1)))
	}
	if cond.OrderBy != "" {
		db = db.Order(cond.OrderBy)
	}
	return db
}

func (r *NssTaskDetailRepos) Find(table string, conditions map[string]interface{}, columns []string) (nssTaskDetails []*ins_due_diligence.NssTaskDetail, err error) {
	if err = r.GetDB(table).Select(columns).Scopes(r.AddQuery(conditions)).Find(&nssTaskDetails).Error; err != nil {
		return nil, err
	}
	return nssTaskDetails, nil
}

func (r *NssTaskDetailRepos) Update(table string, conditions map[string]interface{}, data interface{}) error {
	return r.GetDB(table).Scopes(r.AddQuery(conditions)).Updates(data).Error
}
