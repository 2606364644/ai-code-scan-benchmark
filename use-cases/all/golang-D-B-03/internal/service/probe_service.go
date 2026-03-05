package service

import (
	"time"

	"healthprobe03d/internal/model"
	"healthprobe03d/internal/worker"
)

type ProbeService struct {
	worker *worker.ProbeWorker
}

func NewProbeService(w *worker.ProbeWorker) *ProbeService {
	return &ProbeService{worker: w}
}

func (s *ProbeService) Process(req *model.ProbeRequest) (*model.ProbeResponse, error) {
	resultChan := s.worker.Submit(req)
	select {
	case result := <-resultChan:
		return result, nil
	case <-time.After(30 * time.Second):
		return &model.ProbeResponse{
			Success:   false,
			Processor: req.Processor,
			Message:   "probe timed out",
		}, nil
	}
}
