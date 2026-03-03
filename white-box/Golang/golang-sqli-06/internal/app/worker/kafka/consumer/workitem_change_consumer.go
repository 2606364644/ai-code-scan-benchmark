package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Shopify/sarama"
	"github.com/larksuite/project-oapi-sdk-golang/v2/service/workitem"
	"github.com/samber/lo"
	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/client/feishu"
	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/client/feishu_message"
	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/dao"
	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/dao/gen"
	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/logic"
	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/model"
	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/worker/kafka/common"
	"gitlab.futunn.com/efficiency/dev_workflow/internal/utils"
	fsvcbase "gitlab.futunn.com/efficiency/fsvc_common/base"
	"gitlab.futunn.com/infra/frpc/pkg/log"
)

type FeishuWorkItemChangeConsumer struct {
	feishuClient        *feishu.Client
	workItemDao         *dao.WorkItemDao
	workItemEndpointDao *dao.WorkItemEndpointDao
	oaStaffDao          *dao.OaStaffDao
	devTaskDao          *dao.DevTaskDao
}

func (c *FeishuWorkItemChangeConsumer) HandleMsg(ctx context.Context, session sarama.ConsumerGroupSession, consumerMsg *sarama.ConsumerMessage) (err error) {
	defer func() {
		session.MarkMessage(consumerMsg, "")
		err = fsvcbase.HandleErr(err, nil, recover())
		if err != nil {
			errMsg := fmt.Sprintf("处理同步工作项消息%d-%d时报错: %s", consumerMsg.Partition, consumerMsg.Offset, err.Error())
			feishu_message.SystemNotice(ctx, errMsg)
		}
	}()
	log.Debugf(ctx, "收到同步工作项消息%d-%d: %v", consumerMsg.Partition, consumerMsg.Offset, string(consumerMsg.Value))
	var msg common.WorkItemChangeMessage
	if err = json.Unmarshal(consumerMsg.Value, &msg); err != nil {
		errMsg := fmt.Sprintf("JSON反序列化WorkItemChangeMessage失败: %s", err.Error())
		log.Errorf(ctx, errMsg)
		return fsvcbase.InternalDataFormatErr.New(errMsg)
	}
	if msg.EventType == 1002 {
		/* 工作项删除事件: https://project.feishu.cn/b/helpcenter/1p8d7djs/lvojfwht#03887319 */
		if delErr := c.workItemDao.UpdateByWorkItemInfo(ctx, nil, msg.ProjectKey, msg.WorkItemTypeKey, uint64(msg.WorkItemId), map[string]interface{}{
			"status": "已删除",
		}); delErr != nil {
			return delErr
		}
		return nil
	}

	if !utils.IsNumeric(msg.UserKey) {
		log.Warnf(ctx, "同步工作项消息%d-%d UserKey(%s), 消息由飞书项目系统触发, 不处理该消息", consumerMsg.Partition, consumerMsg.Offset, msg.UserKey)
		return
	}
	userName, userErr := dao.NewOaStaffDao().GetUserByKey(ctx, msg.UserKey)
	if userErr != nil {
		log.Errorf(ctx, "获取飞书项目UserKey对应的用户信息报错: %s", userErr.Error())
	}
	workItemInfo, queryErr := c.feishuClient.QueryWorkItem(ctx, msg.UserKey, msg.ProjectKey, msg.WorkItemTypeKey, msg.WorkItemId)
	if queryErr != nil {
		return queryErr
	} else if workItemInfo == nil {
		log.Warnf(ctx, "同步工作项消息%d-%d UserKey(%s), 在飞书项目中未找到该工作项, 将状态更新为已删除", consumerMsg.Partition, consumerMsg.Offset, msg.UserKey)
		if delErr := c.workItemDao.UpdateByWorkItemInfo(ctx, nil, msg.ProjectKey, msg.WorkItemTypeKey, uint64(msg.WorkItemId), map[string]interface{}{
			"status": "已删除",
		}); delErr != nil {
			return delErr
		}
		return nil
	}
	var workflowInfo *workitem.NodesConnections
	workflowInfo, queryErr = c.feishuClient.QueryWorkflowDetails(ctx, msg.UserKey, msg.ProjectKey, msg.WorkItemTypeKey, msg.WorkItemId)
	if queryErr != nil {
		return queryErr
	}
	if !c.needSyncWorkItem(ctx, msg, workflowInfo, workItemInfo) {
		log.Debugf(ctx, "[%d-%d]工作项不满足同步要求，无需同步", consumerMsg.Partition, consumerMsg.Offset)
		return nil
	}

	var wi model.TWorkItem
	wi.WorkItemProjectKey = *workItemInfo.ProjectKey
	wi.WorkItemTypeKey = *workItemInfo.WorkItemTypeKey
	wi.WorkItemID = uint64(*workItemInfo.ID)
	status := c.getWorkItemStatus(ctx, workItemInfo)
	if status != "" {
		wi.Status = status
	}
	wi.Name = *workItemInfo.Name
	nodeNames := lo.Map(workItemInfo.CurrentNodes, func(node workitem.NodeBasicInfo, _ int) string {
		return *node.Name
	})
	wi.CurrentStage = strings.Join(nodeNames, ";")
	areas, getErr := feishu.GetReleaseAreas(ctx, workItemInfo)
	if getErr != nil {
		return getErr
	}
	wi.Areas = areas
	wi.WorkItemUpdatedAt = time.UnixMilli(*workItemInfo.UpdatedAt)
	users, userErr := c.oaStaffDao.GetStaffByFeishuUserKeys(ctx, []string{*workItemInfo.UpdatedBy})
	if userErr != nil {
		return userErr
	}
	if len(users) == 0 {
		errMsg := fmt.Sprintf("work item updated user %s not found", *workItemInfo.UpdatedBy)
		log.Warnf(ctx, errMsg)
	} else {
		wi.WorkItemUpdatedBy = users[0].Nick
	}
	wi.WorkItemLink = fmt.Sprintf("%s/%s/%s/detail/%d",
		utils.GetFeishuConfig().BaseUrl, *workItemInfo.SimpleName, *workItemInfo.WorkItemTypeKey, *workItemInfo.ID)
	rolesData, getErr := c.getWorkItemRoles(ctx, workItemInfo)
	if getErr != nil {
		return getErr
	}
	wi.Roles = rolesData
	organizations, getErr := c.getOrganizations(ctx, workItemInfo)
	if getErr != nil {
		return getErr
	}
	wi.Organizations = organizations

	apps, listErr := c.devTaskDao.ListAppByWorkItem(ctx, int64(wi.WorkItemID), wi.WorkItemProjectKey, wi.WorkItemTypeKey)
	if listErr != nil {
		return listErr
	} else if len(apps) != 0 {
		wi.RelatedApps = strings.Join(apps, ",")
	}
	if extraInfo, _ := feishu.GetWorkItemExtra(ctx, workItemInfo); extraInfo != nil {
		extra, marshalErr := json.Marshal(extraInfo)
		if marshalErr != nil {
			return marshalErr
		}
		wi.Extra = string(extra)
	}

	taskLogic := logic.NewDevTaskLogic()
	// 更新前变更项详情
	originUsers := make([]string, 0)
	originWorkItem, itemErr := dao.NewWorkItemDao().FindByWorkItemInfo(ctx, *workItemInfo.ProjectKey, *workItemInfo.WorkItemTypeKey, uint64(*workItemInfo.ID))
	if itemErr != nil {
		errMsg := fmt.Sprintf("处理飞书同步时, 获取同步前工作项%d详情报错: %s", *workItemInfo.ID, itemErr.Error())
		feishu_message.SystemNotice(ctx, errMsg)
	} else if originWorkItem != nil {
		itemUsers, itemUserErr := taskLogic.GetWorkItemUsers(ctx, []string{"开发（", "CR（", "负责人", "bug修复人"}, originWorkItem)
		if itemUserErr != nil {
			errMsg := fmt.Sprintf("处理飞书同步时, 获取工作项所有开发CR人员报错: %s", itemUserErr.Error())
			feishu_message.SystemNotice(ctx, errMsg)
		} else if itemUsers != nil {
			originUsers = append(originUsers, itemUsers...)
		}
		log.Debugf(ctx, "需求'%s'(%d)状态变更: %s ——> %s", originWorkItem.Name, originWorkItem.WorkItemID, originWorkItem.Status, wi.Status)
		if utils.IsSubset([]string{wi.Status}, []string{"需求归档", "已结束", "已解决"}) && originWorkItem.Status != wi.Status {
			if finishErr := logic.NewDevTaskLogic().FinishByWorkItem(ctx, userName, &wi); finishErr != nil {
				feishu_message.SystemNotice(ctx, fmt.Sprintf("工作项'%s'已完成, 自动完成变更项报错: %s", *workItemInfo.Name, finishErr.Error()))
			}
		}
	}
	workItemEndpoints, err := c.geneEndpoints(ctx, workItemInfo, workflowInfo)
	if err != nil {
		return err
	}
	if err = dao.Transaction(ctx, func(tx *gen.Query) error {
		if txErr := c.workItemDao.Upsert(ctx, tx, &wi); txErr != nil {
			return txErr
		}
		if txErr := c.workItemEndpointDao.Upsert(ctx, tx, workItemEndpoints...); txErr != nil {
			return txErr
		}
		return nil
	}); err != nil {
		return err
	}
	// 更新后变更项详情
	currentUsers := make([]string, 0)
	currentWorkItem, itemErr := dao.NewWorkItemDao().FindByWorkItemInfo(ctx, *workItemInfo.ProjectKey, *workItemInfo.WorkItemTypeKey, uint64(*workItemInfo.ID))
	if itemErr != nil {
		errMsg := fmt.Sprintf("处理飞书同步时, 获取同步后工作项%d详情报错: %s", *workItemInfo.ID, itemErr.Error())
		feishu_message.SystemNotice(ctx, errMsg)
	} else if currentWorkItem != nil {
		itemUsers, itemUserErr := taskLogic.GetWorkItemUsers(ctx, []string{"开发（", "CR（", "负责人", "bug修复人"}, currentWorkItem)
		if itemUserErr != nil {
			errMsg := fmt.Sprintf("处理飞书同步时, 获取工作项所有开发CR人员报错: %s", itemUserErr.Error())
			feishu_message.SystemNotice(ctx, errMsg)
		} else if itemUsers != nil {
			currentUsers = append(currentUsers, itemUsers...)
		}
	}
	log.Debugf(ctx, "工作项原开发review人员: %v, 变更后: %v", originUsers, currentUsers)
	if !utils.IsSubset(currentUsers, originUsers) {
		// 人员有变动, 更新对应需求已绑定的泳道环境(存在变更项 且 是自动创建的)
		if updateErr := taskLogic.UpdateSwimlaneByWorkItem(ctx, currentWorkItem); updateErr != nil {
			errMsg := fmt.Sprintf("处理飞书同步时, 自动更新泳道环境管理员报错: %s", updateErr.Error())
			feishu_message.SystemNotice(ctx, errMsg)
		}
	}
	return nil
}
