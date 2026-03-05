package monitor

import (
	"context"
	"fmt"

	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/enum"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/config"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/log"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/slice"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/infra/adapter/feishu"
	foa "gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/infra/adapter/ftoa"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/infra/repos"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/logic/nss_task"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/logic/task"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/model/dto"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/worker/cron/base"
)

type CaseMonitor struct {
	base.CommonHandler
	taskQueryLogic    task.QueryLogic
	nssTaskQueryLogic nss_task.QueryLogic
	feishuAdapter     feishu.FeishuRepo
}

func (t *CaseMonitor) InitHandler(ctx context.Context) (err error) {
	db, err := repos.NewDetailDB(ctx)
	if err != nil {
		log.ErrorWithReport(ctx, "init case_monitor get db failed", log.ErrorField(err))
		return err
	}
	t.taskQueryLogic = task.NewQuery(ctx)
	t.nssTaskQueryLogic = nss_task.NewQuery(db)
	t.feishuAdapter = feishu.NewFeishuAdapter()
	return
}

func (t *CaseMonitor) Handler(ctx context.Context) (err error) {

	cond := &dto.TaskCond{
		Status: []int8{enum.TaskStatusNssPendingAudit, enum.TaskStatusFccPending, enum.TaskStatusRiskLevelAudit, enum.TaskStatusRiskLevelReAudit},
	}
	var allIds []uint32
	if allIds, err = t.taskQueryLogic.GetAllIds(ctx, cond); err != nil {
		return
	}
	log.Info(ctx, "获取所有的处于NSS待审核、风险等级初审、风险等级复审的尽调任务 结束", log.Any("count", len(allIds)))

	var (
		cids           []uint64
		cid            uint64
		isHitSanctions bool
	)
	for _, id := range allIds {
		if isHitSanctions, cid, err = t.processOne(ctx, id); err != nil {
			log.ErrorWithReport(ctx, "单个合规任务判断是否命中制裁失败", log.Any("taskId", id), log.ErrorField(err))
			return
		}
		if isHitSanctions {
			cids = append(cids, cid)
		}
	}
	log.Info(ctx, "监控命中制裁case命中cid: 结束", log.Any("cidList", cids))

	if err = t.sendMsg(ctx, cids); err != nil {
		return
	}
	log.Info(ctx, "监控命中制裁case并告警 结束", log.Any("count", len(allIds)))
	return
}

func (t *CaseMonitor) processOne(ctx context.Context, taskId uint32) (isHitSanctions bool, cid uint64, err error) {

	var nssTasks []dto.NssTask
	if nssTasks, err = t.nssTaskQueryLogic.GetNssTasksByWcStatus(ctx, taskId, []string{enum.NssWcResultStatusSync}); err != nil {
		return
	}
	log.Info(ctx, "获取已同步筛查结果的NSS任务 结束", log.Any("taskId", taskId), log.Any("count", len(nssTasks)))

	var count int64
	for _, nssTask := range nssTasks {

		nssTaskDetailCond := &dto.NssTaskDetailListQuery{
			NssTaskId: int64(nssTask.Id),
			IsMatched: enum.MatchResultHit,
			MatchType: []string{enum.WcMatchTypeSanctions},
		}
		if count, err = t.nssTaskQueryLogic.TotalDetailsByCond(ctx, nssTaskDetailCond); err != nil {
			return
		}
		if count > 0 {
			isHitSanctions = true
			cid = nssTask.Cid
			break
		}
	}
	log.Info(ctx, "合规任务判断是否命中制裁 结束", log.Any("isHitSanctions", isHitSanctions))
	return
}

func (t *CaseMonitor) sendMsg(ctx context.Context, cids []uint64) (err error) {
	cids = slice.SliceUnique(cids)
	hitCount := len(cids)
	if hitCount == 0 {
		log.Info(ctx, "没有命中制裁的NSS任务")
		return
	}
	isCut := false
	if hitCount > 10 {
		cids = cids[:10]
		isCut = true
	}
	cidStr := slice.ImplodeWithComma(cids)
	if isCut {
		cidStr += "..."
	}

	var (
		title   = "标题：公司户命中制裁告警"
		content []feishu.PostTagItem
	)
	content = append(content, feishu.PostTagItem{
		TagType: enum.TagTypeText,
		Text:    fmt.Sprintf("命中牛牛号：%v\n命中数量：%v\n", cidStr, hitCount),
	})

	userConfig := config.GetCaseMonitorUserConfig()
	if len(userConfig.User) > 0 {
		oaClient, clientErr := foa.NewClient(ctx)
		if clientErr != nil {
			log.ErrorWithReport(ctx, "获取飞书OA用户信息Client失败", log.Any("err", clientErr))
		}
		if clientErr == nil {
			feishuIdList, oaErr := oaClient.GetFeishuIdByName(ctx, userConfig.User)
			if oaErr != nil {
				log.ErrorWithReport(ctx, "获取飞书OA用户信息失败", log.Any("err", oaErr), log.Any("user", userConfig.User))
			}
			if oaErr == nil {
				for _, feishuId := range feishuIdList {
					content = append(content, feishu.PostTagItem{TagType: enum.TagTypeAt, UserId: feishuId})
				}
			}
		}
	}

	err = t.feishuAdapter.SendPostMsg(ctx, title, content)
	if err != nil {
		log.ErrorWithReport(ctx, "发送飞书告警消息失败", log.ErrorField(err))
	}
	log.Info(ctx, "发送飞书告警消息 结束", log.Any("title", title), log.Any("content", content))
	return
}
