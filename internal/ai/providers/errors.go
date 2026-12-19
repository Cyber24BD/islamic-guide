package providers

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
)

// ErrorCode is a normalized provider error code used by the UI and AI loop.
type ErrorCode string

const (
	CodeAuth            ErrorCode = "auth"
	CodeRateLimit       ErrorCode = "rate_limit"
	CodeTimeout         ErrorCode = "timeout"
	CodeNetwork         ErrorCode = "network"
	CodeBadRequest      ErrorCode = "bad_request"
	CodeNotFound        ErrorCode = "not_found"
	CodeServer          ErrorCode = "server"
	CodeCancelled       ErrorCode = "cancelled"
	CodeInvalidResponse ErrorCode = "invalid_response"
)

// Error is a normalized provider failure.
type Error struct {
	Code    ErrorCode
	Message string
	Status  int
	Cause   error
}

func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return string(e.Code)
}

func (e *Error) Unwrap() error { return e.Cause }

// CodeOf extracts the normalized error code, defaulting to network.
func CodeOf(err error) ErrorCode {
	var pe *Error
	if errors.As(err, &pe) {
		return pe.Code
	}
	if err == nil {
		return ""
	}
	if errors.Is(err, context.Canceled) {
		return CodeCancelled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return CodeTimeout
	}
	return CodeNetwork
}

// MessageBn returns a Bangla-friendly one-line hint for an error code.
func MessageBn(code ErrorCode) string {
	switch code {
	case CodeAuth:
		return "API কী ভুল বা অনুমতিহীন"
	case CodeRateLimit:
		return "অনেক বেশি অনুরোধ — কিছুক্ষণ পরে চেষ্টা করুন"
	case CodeTimeout:
		return "সার্ভারের উত্তর দিতে দেরি হচ্ছে"
	case CodeNetwork:
		return "সার্ভারের সাথে সংযোগ করা যায়নি"
	case CodeBadRequest:
		return "অনুরোধটি গ্রহণযোগ্য নয়"
	case CodeNotFound:
		return "মডেল বা ঠিকানা পাওয়া যায়নি"
	case CodeServer:
		return "সার্ভারে সমস্যা হয়েছে"
	case CodeCancelled:
		return "অনুরোধ বাতিল হয়েছে"
	case CodeInvalidResponse:
		return "সার্ভারের উত্তর বোঝা যায়নি"
	default:
		return "AI অনুরোধ ব্যর্থ হয়েছে"
	}
}

func normalizeTransportError(ctx context.Context, err error) *Error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return &Error{Code: CodeCancelled, Message: "request cancelled", Cause: err}
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return &Error{Code: CodeTimeout, Message: "request timed out", Cause: err}
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return &Error{Code: CodeTimeout, Message: "request timed out", Cause: err}
	}
	return &Error{Code: CodeNetwork, Message: "cannot reach AI provider: " + err.Error(), Cause: err}
}

func statusError(status int, body []byte) *Error {
	msg := "provider returned HTTP " + fmt.Sprint(status)
	if detail := errorMessageFromBody(body); detail != "" {
		msg = detail
	}
	code := CodeServer
	switch {
	case status == 401 || status == 403:
		code = CodeAuth
	case status == 404:
		code = CodeNotFound
	case status == 408:
		code = CodeTimeout
	case status == 429:
		code = CodeRateLimit
	case status >= 400 && status < 500:
		code = CodeBadRequest
	case status >= 500:
		code = CodeServer
	}
	return &Error{Code: code, Message: msg, Status: status}
}

func validateBaseURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", &Error{Code: CodeBadRequest, Message: "provider base URL must be http(s)://host/..."}
	}
	return raw, nil
}
