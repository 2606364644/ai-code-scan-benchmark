package rmq

import (
	"gitlab.futunn.com/esop-golang/rmq-guard/pkg/rmq"
	"gitlab.futunn.com/esop-micro/grant-biz-svr/internal/app/logic/iso_nso/iso_nso_event"
	"gitlab.futunn.com/esop-micro/grant-biz-svr/internal/app/worker/rmq/iso_nso"
	layerRmq "gitlab.futunn.com/infra/frpc/pkg/thirdparty/mq/rmq"
)

func init() {
	// ISO/NSO消费者
	if err := layerRmq.RegisterConsumer("grant_biz", "iso_nso_calculate", rmq.WrapSwimlaneHandle(rmq.RegisterConsumerHandle(
		iso_nso.Handle,
		new(iso_nso_event.IsoNsoCalculateEvent),
		rmq.ConsumeEndpointForCompanyId,
		rmq.ConsumeEndpointForGroupId,
		rmq.ConsumeEndpointForOperator))); err != nil {
		panic("failed to register consumer")
	}
}
