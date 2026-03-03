
func Handle(ctx context.Context, delivery amqp.Delivery, msg event.Event) error {
	return (&IsoNsoWorker{}).Handle(ctx, delivery, msg)
}

func (i *IsoNsoWorker) Handle(ctx context.Context, delivery amqp.Delivery, msg event.Event) error {
	// 1. 获取消息
	calculateEvent, ok := msg.(*iso_nso_event.IsoNsoCalculateEvent)
	if !ok {
		return delivery.Ack(false)
	}
	logger.Info(ctx, "IsoNsoWorker_Handle_begin", log.Any("employeeId", calculateEvent.EmployeeId))

	// 2. 初始化
	err := i.init(ctx)
	if err != nil {
		report.Error("IsoNsoWorker_EventHandle_Error")
		return delivery.Ack(false)
	}

	// 3. 判断是否获取到分布式锁能进入
	pass, err := i.checkLock(ctx, calculateEvent)
	if err != nil {
		report.Error("IsoNsoWorker_EventHandle_Error")
		return delivery.Ack(false)
	}
	if !pass {
		return delivery.Ack(false)
	}

	// 3. 执行进行处理
	_, err = i.isoNsoLogic.ExecuteCalculateTask(ctx, calculateEvent.EmployeeId, false, false)
	if err != nil {
		_ = i.releaseLock(ctx, calculateEvent)
		report.Error("IsoNsoWorker_EventHandle_Error")
		return delivery.Ack(false)
	}

	// 4. 计算后进行释放锁
	_ = i.releaseLock(ctx, calculateEvent)
	return delivery.Ack(false)
}