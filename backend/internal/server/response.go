package server

import (
	"encoding/json"
	"net/http"
)

// APIError 表示统一错误响应体中的错误详情
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type dataEnvelope struct {
	Data any `json:"data"`
}

type errorEnvelope struct {
	Error APIError `json:"error"`
}

// writeJSON 统一写出 JSON 响应
// 注意：必须先设置 Header，再调用 WriteHeader，顺序反了 Content-Type 会失效
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeData(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, dataEnvelope{Data: data})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorEnvelope{
		Error: APIError{
			Code:    code,
			Message: message,
		},
	})
}