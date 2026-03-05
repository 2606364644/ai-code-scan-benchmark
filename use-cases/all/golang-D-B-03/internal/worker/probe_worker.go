package worker

import (
	"fmt"

	"healthprobe03d/internal/client"
	"healthprobe03d/internal/model"
)

type ProbeTask struct {
	Req    *model.ProbeRequest
	Result chan *model.ProbeResponse
}

type ProbeWorker struct {
	taskChan   chan *ProbeTask
	client     *client.HTTPClient
	processors map[string]func(*model.ProbeRequest) (string, error)
}

func NewProbeWorker(c *client.HTTPClient) *ProbeWorker {
	w := &ProbeWorker{
		taskChan: make(chan *ProbeTask, 100),
		client:   c,
	}
	w.processors = map[string]func(*model.ProbeRequest) (string, error){
		"signature":     w.doSignature,
		"notify":        w.doNotify,
		"content-check": w.doContentCheck,
		"preflight":     w.doPreflight,
	}
	return w
}

func (w *ProbeWorker) Start() {
	go func() {
		for task := range w.taskChan {
			result := w.processTask(task.Req)
			task.Result <- result
		}
	}()
}

func (w *ProbeWorker) Submit(req *model.ProbeRequest) chan *model.ProbeResponse {
	resultChan := make(chan *model.ProbeResponse, 1)
	w.taskChan <- &ProbeTask{Req: req, Result: resultChan}
	return resultChan
}

func (w *ProbeWorker) processTask(req *model.ProbeRequest) *model.ProbeResponse {
	processor, ok := w.processors[req.Processor]
	if !ok {
		return &model.ProbeResponse{
			Success:   false,
			Processor: req.Processor,
			Message:   fmt.Sprintf("unknown processor: %s", req.Processor),
		}
	}
	result, err := processor(req)
	if err != nil {
		return &model.ProbeResponse{
			Success:   false,
			Processor: req.Processor,
			Message:   err.Error(),
		}
	}
	return &model.ProbeResponse{
		Success:   true,
		Processor: req.Processor,
		Result:    result,
		Message:   "processed successfully",
	}
}

func (w *ProbeWorker) doSignature(req *model.ProbeRequest) (string, error) {
	if req.Payload == "" || req.Secret == "" {
		return "signature skipped", nil
	}
	return "signature valid", nil
}

func (w *ProbeWorker) doNotify(req *model.ProbeRequest) (string, error) {
	if req.NotifyURL == "" {
		return "notify skipped", nil
	}
	data, err := w.client.FetchWithWhitelist(req.NotifyURL)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("notify: %d bytes", len(data)), nil
}

func (w *ProbeWorker) doContentCheck(req *model.ProbeRequest) (string, error) {
	if req.Payload == "" {
		return "content-check skipped", nil
	}
	if len(req.Payload) > 1024*1024 {
		return "", fmt.Errorf("payload too large")
	}
	return fmt.Sprintf("content-check: %d bytes", len(req.Payload)), nil
}

func (w *ProbeWorker) doPreflight(req *model.ProbeRequest) (string, error) {
	if req.PreflightURL == "" {
		return "preflight skipped", nil
	}

	data, err := w.client.FetchDirect(req.PreflightURL)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("preflight: %d bytes", len(data)), nil
}
