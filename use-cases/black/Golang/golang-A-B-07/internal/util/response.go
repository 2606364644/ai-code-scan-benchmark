package util

type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func SuccessResp(data interface{}) APIResponse {
	return APIResponse{Code: 0, Message: "success", Data: data}
}

func ErrResp(code int, msg string) APIResponse {
	return APIResponse{Code: code, Message: msg}
}

func ErrBadRequest(msg string) APIResponse {
	return ErrResp(400, msg)
}

func ErrInternal(msg string) APIResponse {
	return ErrResp(500, msg)
}

func ErrNotFound(msg string) APIResponse {
	return ErrResp(404, msg)
}
