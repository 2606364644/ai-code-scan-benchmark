package dispatcher

import (
	"alertinjection03/internal/executor"
	"alertinjection03/internal/model"
	"fmt"
	"log"
)

type HandlerFunc func(req *model.AlertRequest) (string, error)

type AlertDispatcher struct {
	handlers map[string]HandlerFunc
	exec     *executor.ScriptExecutor
}

func NewAlertDispatcher() *AlertDispatcher {
	d := &AlertDispatcher{
		exec: executor.NewScriptExecutor(),
	}
	d.handlers = map[string]HandlerFunc{
		"email":   d.handleEmail,
		"sms":     d.handleSMS,
		"script":  d.handleScript,
		"webhook": d.handleWebhook,
	}
	return d
}

func (d *AlertDispatcher) Dispatch(req *model.AlertRequest) (string, error) {
	h, ok := d.handlers[req.AlertType]
	if !ok {
		return "", fmt.Errorf("unknown alert_type: %s", req.AlertType)
	}
	return h(req)
}

func (d *AlertDispatcher) handleEmail(req *model.AlertRequest) (string, error) {
	log.Printf("[email] sending alert to %s: %s", req.Recipients, req.Message)
	return fmt.Sprintf("email sent to %s", req.Recipients), nil
}

func (d *AlertDispatcher) handleSMS(req *model.AlertRequest) (string, error) {
	log.Printf("[sms] sending sms to %s: %s", req.Recipients, req.Message)
	return fmt.Sprintf("sms sent to %s", req.Recipients), nil
}

func (d *AlertDispatcher) handleScript(req *model.AlertRequest) (string, error) {
	scriptPath := req.ScriptPath
	if scriptPath == "" {
		scriptPath = "/usr/local/bin/alert_handler.sh"
	}
	return d.exec.RunScript(scriptPath, req.ScriptArgs)
}

func (d *AlertDispatcher) handleWebhook(req *model.AlertRequest) (string, error) {
	log.Printf("[webhook] would notify %s (not implemented)", req.WebhookURL)
	return "webhook logged", nil
}
