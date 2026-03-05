package base

import (
	"context"

	"gitlab.futunn.com/integrated-crm/db_util"
)

type Job struct {
	handler Handler
}

func NewJob(handler Handler) *Job {
	return &Job{handler: handler}
}

func (job *Job) Run(ctx context.Context) (err error) {
	ctx = db_util.SetDbToCtx(ctx)
	if err = job.handler.InitHandler(ctx); err != nil {
		return
	}
	if err = job.handler.BeforeHandle(ctx); err != nil {
		return
	}
	if err = job.handler.Handler(ctx); err != nil {
		return
	}
	return
}

type Handler interface {
	InitHandler(ctx context.Context) error
	BeforeHandle(ctx context.Context) error
	Handler(ctx context.Context) error
}

type CommonHandler struct{}

func (handle *CommonHandler) InitHandler(ctx context.Context) (err error) {
	return
}

func (handle *CommonHandler) BeforeHandle(ctx context.Context) (err error) {
	return
}

func (handle *CommonHandler) Handler(ctx context.Context) (err error) {
	return
}
