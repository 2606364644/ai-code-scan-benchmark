package service

import (
	"fmt"
	"logisticsbatch03/internal/model"
	"logisticsbatch03/internal/repository"
	"logisticsbatch03/internal/util"
)

type UpdateTask struct {
	Clause string
	Result chan error
}

type ShipmentService struct {
	repo     *repository.ShipmentRepository
	taskChan chan UpdateTask
}

func NewShipmentService(repo *repository.ShipmentRepository) *ShipmentService {
	s := &ShipmentService{
		repo:     repo,
		taskChan: make(chan UpdateTask, 100),
	}
	s.StartWorker()
	return s
}

func (s *ShipmentService) StartWorker() {
	go func() {
		for task := range s.taskChan {

			err := s.repo.BatchUpdateByClause(task.Clause)
			task.Result <- err
		}
	}()
}

func (s *ShipmentService) BatchUpdate(req *model.BatchUpdateRequest) (*model.BatchUpdateResponse, error) {
	switch req.OpType {
	case "batch_clause":

		if !util.ValidateClausePartial(req.Clause) {
			return &model.BatchUpdateResponse{Success: false, Error: "invalid clause"}, nil
		}
		resultCh := make(chan error, 1)
		s.taskChan <- UpdateTask{Clause: req.Clause, Result: resultCh}
		if err := <-resultCh; err != nil {
			return &model.BatchUpdateResponse{Success: false, Error: err.Error()}, nil
		}
		return &model.BatchUpdateResponse{Success: true, Message: "batch update completed"}, nil
	case "status":

		shipments, err := s.repo.FindByStatus(req.Status)
		if err != nil { return &model.BatchUpdateResponse{Success: false, Error: err.Error()}, nil }
		return &model.BatchUpdateResponse{Success: true, Message: fmt.Sprintf("found %d shipments", len(shipments))}, nil
	default:
		return &model.BatchUpdateResponse{Success: false, Error: "unknown op_type"}, nil
	}
}
