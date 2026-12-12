package apierror

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const requestIDKey = "X-Request-ID"

type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Response struct {
	ErrorCode   string       `json:"error_code"`
	Message     string       `json:"message"`
	RequestID   string       `json:"request_id,omitempty"`
	FieldErrors []FieldError `json:"field_errors,omitempty"`
}

func BadRequest(c *gin.Context, code string, fieldErrors []FieldError) {
	write(c, http.StatusBadRequest, code, fieldErrors, nil)
}

func NotFound(c *gin.Context, code string) {
	write(c, http.StatusNotFound, code, nil, nil)
}

func Internal(c *gin.Context, err error) {
	write(c, http.StatusInternalServerError, "internal_server_error", nil, err)
}

func Write(c *gin.Context, status int, code string, fieldErrors []FieldError, err error) {
	write(c, status, code, fieldErrors, err)
}

func write(c *gin.Context, status int, code string, fieldErrors []FieldError, err error) {
	locale := normalizeLocale(c.GetHeader("Accept-Language"))
	requestID := requestIDFromContext(c)

	if err != nil {
		log.Printf("[api] request_id=%s status=%d code=%s error=%v", requestID, status, code, err)
	}

	resp := Response{
		ErrorCode: code,
		Message:   localize(code, locale, nil),
		RequestID: requestID,
	}
	if len(fieldErrors) > 0 {
		resp.FieldErrors = fieldErrors
	}
	c.JSON(status, resp)
}

func LocalizedFieldError(locale string, field, code string, meta map[string]any) FieldError {
	normalizedLocale := normalizeLocale(locale)
	return FieldError{
		Field:   field,
		Code:    code,
		Message: localize(code, normalizedLocale, meta),
	}
}

func requestIDFromContext(c *gin.Context) string {
	if value, ok := c.Get(requestIDKey); ok {
		if reqID, ok := value.(string); ok {
			return reqID
		}
	}
	return ""
}

func normalizeLocale(header string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(header)), "zh") {
		return "zh-CN"
	}
	return "en"
}

func localize(code, locale string, meta map[string]any) string {
	if locale == "zh-CN" {
		return localizeZH(code, meta)
	}
	return localizeEN(code, meta)
}

func localizeEN(code string, meta map[string]any) string {
	switch code {
	case "invalid_request_body":
		return "Invalid request body."
	case "invalid_id":
		return "Invalid resource id."
	case "event_not_found":
		return "Event not found."
	case "raw_record_not_found":
		return "Raw record not found."
	case "sync_run_not_found":
		return "Sync run not found."
	case "source_descriptor_not_found":
		return "Source descriptor not found."
	case "validation_failed":
		return "Request validation failed."
	case "source_type_unsupported":
		return "Unsupported source type."
	case "unknown_field":
		return "Field is not declared in the source descriptor."
	case "required":
		return "This field is required."
	case "string_expected":
		return "Expected a string value."
	case "integer_expected":
		return "Expected an integer value."
	case "boolean_expected":
		return "Expected a boolean value."
	case "string_list_expected":
		return "Expected a string array."
	case "string_list_item_expected":
		return "Array items must all be strings."
	case "string_list_item_empty":
		return "Array items must not be empty strings."
	case "option_not_allowed":
		return "Value is outside the allowed options."
	case "env_not_allowed":
		return "This field does not allow env: values."
	case "min_value":
		return "Value is below the allowed minimum of " + intMeta(meta, "min") + "."
	case "max_value":
		return "Value exceeds the allowed maximum of " + intMeta(meta, "max") + "."
	case "min_items":
		return "At least " + intMeta(meta, "min_items") + " item(s) are required."
	case "invalid_json":
		return "config_json must be valid JSON."
	case "json_object_required":
		return "config_json must be a JSON object."
	case "invalid_settings":
		return "Settings value is invalid."
	case "internal_server_error":
		return "Internal server error."
	default:
		return "Unexpected error."
	}
}

func localizeZH(code string, meta map[string]any) string {
	switch code {
	case "invalid_request_body":
		return "请求体格式不正确。"
	case "invalid_id":
		return "资源 ID 不合法。"
	case "event_not_found":
		return "未找到对应事件。"
	case "raw_record_not_found":
		return "未找到对应原始记录。"
	case "sync_run_not_found":
		return "未找到对应同步记录。"
	case "source_descriptor_not_found":
		return "未找到对应的数据源 descriptor。"
	case "validation_failed":
		return "请求校验失败。"
	case "source_type_unsupported":
		return "不支持的数据源类型。"
	case "unknown_field":
		return "字段未在 source descriptor 中声明。"
	case "required":
		return "必填字段不能为空。"
	case "string_expected":
		return "应为字符串。"
	case "integer_expected":
		return "应为整数。"
	case "boolean_expected":
		return "应为布尔值。"
	case "string_list_expected":
		return "应为字符串数组。"
	case "string_list_item_expected":
		return "数组项必须全部为字符串。"
	case "string_list_item_empty":
		return "数组项不能为空字符串。"
	case "option_not_allowed":
		return "值不在允许的枚举范围内。"
	case "env_not_allowed":
		return "该字段不允许使用 env: 值。"
	case "min_value":
		return "不能小于 " + intMeta(meta, "min") + "。"
	case "max_value":
		return "不能大于 " + intMeta(meta, "max") + "。"
	case "min_items":
		return "至少需要 " + intMeta(meta, "min_items") + " 项。"
	case "invalid_json":
		return "config_json 必须是合法 JSON。"
	case "json_object_required":
		return "config_json 必须是 JSON 对象。"
	case "invalid_settings":
		return "设置值不合法。"
	case "internal_server_error":
		return "服务器内部错误。"
	default:
		return "发生未知错误。"
	}
}

func intMeta(meta map[string]any, key string) string {
	if meta == nil {
		return "0"
	}
	switch value := meta[key].(type) {
	case int:
		return strconv.Itoa(value)
	case int32:
		return strconv.Itoa(int(value))
	case int64:
		return strconv.FormatInt(value, 10)
	case float64:
		return strconv.Itoa(int(value))
	default:
		return "0"
	}
}
