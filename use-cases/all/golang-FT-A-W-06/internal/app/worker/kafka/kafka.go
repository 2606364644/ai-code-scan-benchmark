package kafka

import (
	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/client/feishu"
	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/dao"
	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/worker/kafka/common"
	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/worker/kafka/consumer"
	"gitlab.futunn.com/infra/frpc/pkg"
	"gitlab.futunn.com/infra/frpc/pkg/errors"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/mq/kafka"
)

func init() {
	pkg.RegisterInit(func() error {
		feishuClient := feishu.GetClient()
		workItemDao := dao.NewWorkItemDao()
		workItemEndpointDao := dao.NewWorkItemEndpointDao()
		oaStaffDao := dao.NewOaStaffDao()
		devTaskDao := dao.NewDevTaskDao()
		workItemBatchUpdateConsumer := consumer.NewFeishuWorkItemBatchUpdateConsumer(feishuClient)
		if err := kafka.RegisterConsumer(common.KafkaConfigKey, common.WorkItemBatchUpdateConsumerKey, workItemBatchUpdateConsumer.HandleMsg); err != nil {
			return errors.WithMessagef(err, "Register consumer(%s) fail: %s", common.WorkItemBatchUpdateConsumerKey, err.Error())
		}
		workItemChangeConsumer := consumer.NewFeishuWorkItemChangeConsumer(feishuClient, workItemDao, workItemEndpointDao, oaStaffDao, devTaskDao)
		if err := kafka.RegisterConsumer(common.KafkaConfigKey, common.WorkItemChangeConsumerKey, workItemChangeConsumer.HandleMsg); err != nil {
			return errors.WithMessagef(err, "Register consumer(%s) fail: %s", common.WorkItemChangeConsumerKey, err.Error())
		}

		gitlabEventConsumer := consumer.NewGitlabEventConsumer()
		if err := kafka.RegisterConsumer(common.KafkaConfigKey, common.GitLabEventKey, gitlabEventConsumer.HandleMsg); err != nil {
			return errors.WithMessagef(err, "Register consumer(%s) fail: %s", common.GitLabEventKey, err.Error())
		}

		devTaskEventConsumer := consumer.NewDevTaskEventConsumer()
		if err := kafka.RegisterConsumer(common.KafkaConfigKey, common.DevTaskEventKey, devTaskEventConsumer.HandleMsg); err != nil {
			return errors.WithMessagef(err, "Register consumer(%s) fail: %s", common.DevTaskEventKey, err.Error())
		}

		artifactTagConsumer := consumer.NewArtifactTagConsumer()
		if err := kafka.RegisterConsumer(common.KafkaConfigKey, common.ArtifactTagKey, artifactTagConsumer.HandleMsg); err != nil {
			return errors.WithMessagef(err, "Register consumer(%s) fail: %s", common.ArtifactTagKey, err.Error())
		}

		planJobEventConsumer := consumer.NewPlanJobEventConsumer()
		if err := kafka.RegisterConsumer(common.KafkaConfigKey, common.PlanJobEventKey, planJobEventConsumer.HandleMsg); err != nil {
			return errors.WithMessagef(err, "Register consumer(%s) fail: %s", common.PlanJobEventKey, err.Error())
		}

		return nil
	})
}
