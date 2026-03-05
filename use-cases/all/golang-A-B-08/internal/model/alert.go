package model

type Alert struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	ConditionStr string `json:"condition_str"`
	Status      string `json:"status"`
	TenantID    int64  `json:"tenant_id"`
}

type AlertRuleRequest struct {
	OpType       string `json:"op_type" binding:"required"`
	ConditionStr string `json:"condition_str"`
	Threshold    int    `json:"threshold"`
}

type AlertRuleResponse struct {
	OpType  string `json:"op_type"`
	Count   int    `json:"count,omitempty"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}