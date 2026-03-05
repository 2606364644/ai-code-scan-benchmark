package business

import (
	"context"
	"encoding/json"
	"sync"

	"gitlab.futunn.com/infra/frpc/pkg/goroutinepool"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/enum"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/errors"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/env"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/log"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/utils"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/infra/adapter/world_check"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/infra/repos"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/logic/nss_task"
	db_model "gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/model/db/ins_due_diligence"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/model/dto"
)

type NssTaskBus struct {
	nssTaskLogic *nss_task.NssTaskLogic
	queryLogic   nss_task.QueryLogic
	updateLogic  nss_task.UpdateLogic
}

func NewNssTask(ctx context.Context) (*NssTaskBus, error) {
	db, err := repos.NewDetailDB(ctx)
	if err != nil {
		log.ErrorWithReport(ctx, "Nss编排层获取db链接错误", log.ErrorField(err))
		return nil, errors.NewErrTypeSystem(ctx)
	}
	return &NssTaskBus{
		nssTaskLogic: nss_task.NewNssTaskLogic(),
		queryLogic:   nss_task.NewQuery(db),
		updateLogic:  nss_task.NewUpdate(db),
	}, nil
}

func (bus *NssTaskBus) NssListView(ctx context.Context, taskId uint32) (list []*dto.NssTaskView, err error) {
	return bus.nssTaskLogic.GetListView(ctx, taskId)
}

func (bus *NssTaskBus) MarkNssTask(ctx context.Context, markInfo *dto.MarkNssTask) (err error) {
	return bus.nssTaskLogic.MarkNssTask(ctx, markInfo)
}

func (bus *NssTaskBus) GetEntityInfo(ctx context.Context, nssTaskId int64) (entityInfo *dto.NssTaskEntityInfo, err error) {
	log.Info(ctx, "获取nss任务实体信息", log.Any("nssTaskId", nssTaskId))
	entityInfo, err = bus.queryLogic.GetEntityInfo(ctx, nssTaskId)
	log.Info(ctx, "获取nss任务实体信息-结束", log.Any("entityInfo", entityInfo))
	return
}

func (bus *NssTaskBus) NssWcResults(ctx context.Context, cond *dto.NssTaskDetailListQuery) (list []*db_model.NssTaskDetail, page *dto.Page, err error) {

	var totalCount int64
	if totalCount, err = bus.queryLogic.TotalDetailsByCond(ctx, cond); err != nil {
		return
	}
	if page = utils.GetPaginator(cond.PageNum, cond.PageSize, totalCount); page.TotalCount == 0 {
		return
	}
	if list, err = bus.queryLogic.GetDetailsByCond(ctx, cond); err != nil {
		return
	}
	log.Info(ctx, "获取nss任务wc结果-结束")
	return
}

func (bus *NssTaskBus) NssWcProfile(ctx context.Context, nssTaskId int64, nssTaskDetailId int64) (detail *db_model.NssTaskDetail, caseResult *dto.CaseResult, profile *dto.ProfileInfo, err error) {

	if detail, err = bus.queryLogic.GetNssTaskDetailById(ctx, nssTaskId, nssTaskDetailId); err != nil {
		return
	}
	if detail == nil {
		err = errors.ProfileNotExistErr.Wrap()
		log.WarnWithReport(ctx, "获取nss任务wc结果失败", log.ErrorField(err), log.Any("nss_task_id", nssTaskId), log.Any("nss_task_detail_id", nssTaskDetailId))
		return
	}

	var wg sync.WaitGroup
	wg.Add(2)
	caseResult = &dto.CaseResult{}
	profile = &dto.ProfileInfo{}

	_ = goroutinepool.Submit(func() {
		defer wg.Done()
		if err = json.Unmarshal([]byte(detail.ResultData), caseResult); err != nil {
			err = errors.JsonUnmarshalErr.Wrap()
			log.WarnWithReport(ctx, "解析命中信息失败", log.ErrorField(err), log.Any("nss_task_id", nssTaskId), log.Any("nss_task_detail_id", nssTaskDetailId))
			return
		}
	})

	_ = goroutinepool.Submit(func() {
		defer wg.Done()
		if env.IsSg() {

			caseDetail, err2 := world_check.NewWorldCheckAdapter().GetCaseDetail(ctx, &dto.CaseResult{ReferenceId: detail.ProfileId}, detail.CaseSystemId)
			if err2 != nil {
				log.WarnWithReport(ctx, "获取资料库信息失败", log.ErrorField(err2), log.Any("nss_task_id", nssTaskId), log.Any("nss_task_detail_id", nssTaskDetailId))
			} else {
				profile = caseDetail.Profile
			}
		} else {
			if err = json.Unmarshal([]byte(detail.ProfileData), profile); err != nil {
				err = errors.JsonUnmarshalErr.Wrap()
				log.WarnWithReport(ctx, "解析资料库信息失败", log.ErrorField(err), log.Any("nss_task_id", nssTaskId), log.Any("nss_task_detail_id", nssTaskDetailId))
				return
			}
		}
	})
	wg.Wait()

	log.Info(ctx, "获取nss任务wc资料库结果-结束", log.Any("profile", profile))
	return
}

func (bus *NssTaskBus) validateTaskStatusForAudit(ctx context.Context, nssTaskId int64) error {
	if !env.IsSg() {
		return nil
	}

	db, err := repos.NewDetailDB(ctx)
	if err != nil {
		return err
	}

	nssTask, err := bus.queryLogic.GetById(ctx, nssTaskId)
	if err != nil {
		return err
	}

	task, err := repos.NewTaskRepos(db).First(ctx, map[string]interface{}{"id": nssTask.TaskId}, []string{"status"}, "id")
	if err != nil {
		return err
	}

	if task == nil || (task.Status != enum.TaskStatusNssPendingAudit && task.Status != enum.TaskStatusRiskLevelAudit) {
		return errors.NewErrTypeUserWithCode(ctx, errors.NssTaskMarkStatusErr)
	}

	return nil
}

func (bus *NssTaskBus) AuditNssWcResult(ctx context.Context, cond *dto.NssTaskDetailListQuery, matchStatus, reason string) (err error) {

	var list []*db_model.NssTaskDetail
	if list, err = bus.queryLogic.GetDetailsByCond(ctx, cond); err != nil {
		return
	}
	if int64(len(list)) != cond.SelectScope.Total {
		log.Info(ctx, "nss任务wc结果数量有变化", log.Any("cond", cond))
		return errors.NewErrTypeUserWithCode(ctx, errors.DataHasRefreshedErr)
	}

	if err = bus.validateTaskStatusForAudit(ctx, cond.NssTaskId); err != nil {
		return
	}

	detailIds := make([]int64, 0, len(list))
	for _, detail := range list {
		detailIds = append(detailIds, int64(detail.Id))
	}
	if err = bus.updateLogic.AuditWcResults(ctx, cond.NssTaskId, detailIds, matchStatus, reason); err != nil {
		return
	}
	log.Info(ctx, "批量审核nss任务wc结果-结束", log.Any("cond", cond), log.Any("matchStatus", matchStatus), log.Any("reason", reason))
	return
}
