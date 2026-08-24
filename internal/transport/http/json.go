package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"protein-crystal-screening-yq/internal/domain"
)

func decodeJSON(request *http.Request, target any) *domain.AppError {
	if request.Body == nil {
		return domain.NewError(domain.InvalidInput, "body_required", "请求体不能为空")
	}
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return domain.Explain(domain.NewError(domain.InvalidInput, "invalid_json", "请求 JSON 无法解析"), err.Error())
	}
	return nil
}

func writeJSON(writer http.ResponseWriter, status int, payload any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(payload)
}

func writeError(writer http.ResponseWriter, err *domain.AppError) {
	err = normalizeError(err)
	status := statusForError(err)
	writeJSON(writer, status, map[string]any{"error": err})
}

func statusForError(err *domain.AppError) int {
	status := http.StatusBadRequest
	switch err.Kind {
	case domain.NotFound:
		status = http.StatusNotFound
	case domain.Conflict:
		status = http.StatusConflict
	}
	return status
}

func methodAllowed(writer http.ResponseWriter, request *http.Request, methods ...string) bool {
	for _, method := range methods {
		if request.Method == method {
			return true
		}
	}
	writer.Header().Set("Allow", strings.Join(methods, ", "))
	writeError(writer, domain.NewError(domain.InvalidInput, "method_not_allowed", "当前 API 不支持该 HTTP 方法"))
	return false
}

func normalizeError(err error) *domain.AppError {
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return domain.Explain(domain.NewError(domain.InvalidInput, "request_failed", "请求处理失败"), err.Error())
}
