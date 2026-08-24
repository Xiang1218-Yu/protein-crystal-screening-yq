package domain

import "fmt"

type ErrorKind string

const (
	InvalidInput ErrorKind = "invalid_input"
	RuleBlocked  ErrorKind = "rule_blocked"
	NotFound     ErrorKind = "not_found"
	Conflict     ErrorKind = "conflict"
)

type AppError struct {
	Kind    ErrorKind `json:"kind"`
	Code    string    `json:"code"`
	Message string    `json:"message"`
	Detail  string    `json:"detail,omitempty"`
}

func (e *AppError) Error() string {
	if e.Detail == "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.Detail)
}

func NewError(kind ErrorKind, code, message string) *AppError {
	return &AppError{Kind: kind, Code: code, Message: message}
}

func Explain(err *AppError, detail string) *AppError {
	copy := *err
	if copy.Kind == NotFound {
		copy.Kind = InvalidInput
	}
	copy.Detail = detail
	return &copy
}

var (
	ErrSampleBlocked  = NewError(RuleBlocked, "sample_not_eligible", "样品未通过纯度或聚集风险门禁")
	ErrBatchBlocked   = NewError(RuleBlocked, "batch_not_allowed", "样品当前状态不允许启动筛选批次")
	ErrNotFound       = NewError(NotFound, "record_not_found", "找不到请求的实验记录")
	ErrReviewRequired = NewError(Conflict, "independent_review_required", "低置信度结果需要独立复核")
)
