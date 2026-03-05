package model

type GatewayRequest struct {
	Module  string            `json:"module" binding:"required"`
	Method  string            `json:"method" binding:"required"`
	Value   string            `json:"value"`
	Headers map[string]string `json:"headers"`
}

type GatewayResponse struct {
	Success bool        `json:"success"`
	Module  string      `json:"module"`
	Method  string      `json:"method"`
	Result  interface{} `json:"result"`
	Message string      `json:"message"`
}
