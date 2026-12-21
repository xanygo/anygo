//  Copyright(C) 2024 github.com/hidu  All Rights Reserved.
//  Author: hidu <duv123+git@gmail.com>
//  Date: 2024-10-31

package xerror

import (
	"errors"
	"io/fs"
	"strconv"
	"strings"

	"github.com/xanygo/anygo/internal/zerror"
)

type TraceError interface {
	error
	TraceData() map[string]any
}

const (
	CodeNotFound = iota + 1000
	CodeAlreadyExist
	CodeInvalidParam
	CodeDuplicateKey
	CodeClosed
)

var (
	NotFound     = NewCodeError(CodeNotFound, "not found")                 // 错误：数据找不到
	Closed       = NewCodeError(CodeClosed, "closed")                      // 错误：已关闭
	AlreadyExist = NewCodeError(CodeAlreadyExist, "already exists")        // 错误：已存在
	InvalidParam = NewCodeError(CodeInvalidParam, "invalid param")         // 错误：无效的请求参数
	DuplicateKey = NewCodeError(CodeDuplicateKey, "duplicate primary key") // 错误：重复的主键
)

var (
	ErrBreak   = zerror.ErrBreak   // 用于跳过 xmap.Range 这类循环的特殊标记
	ErrSkipOne = zerror.ErrSkipOne // 跳过当前一条数据, 是 ErrBreak 的细化类型
	ErrSkipAll = zerror.ErrSkipAll // 跳过所有数据，是 ErrBreak 的细化类型
)

var (
	ErrInvalidType    = zerror.ErrInvalidType                 // 错误的数据类型
	ErrAlreadyRunning = errors.New("task is already running") // 错误：任务已在运行中
	ErrUnSupport      = zerror.ErrUnSupport                   // 不支持的操作
)

// IsNotFound 判断是否资源不存在错误
func IsNotFound(err error) bool {
	if errors.Is(err, NotFound) || errors.Is(err, fs.ErrNotExist) {
		return true
	}
	var ae NotExistsError
	if errors.As(err, &ae) {
		return ae.NotExists()
	}
	txt := err.Error()
	// 其他的情况，比如 gorm.ErrRecordNotFound
	return strings.Contains(txt, "not found") ||
		strings.Contains(txt, "does not exist") ||
		strings.Contains(txt, "doesn't exist")
}

// IsAlreadyExists 判断是否已存在错误
func IsAlreadyExists(err error) bool {
	if errors.Is(err, AlreadyExist) || errors.Is(err, fs.ErrExist) {
		return true
	}
	txt := err.Error()
	// 其他的情况，比如 TopK: key already exists
	return strings.Contains(txt, "already exists")
}

type NotExistsError interface {
	NotExists() bool
}

// IsInvalidParam 判断是否参数不对的错误
func IsInvalidParam(err error) bool {
	return errors.Is(err, InvalidParam)
}

func String(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func NewStatusError(code int64) *StatusError {
	return &StatusError{
		Code: code,
	}
}

var _ CodeError = (*StatusError)(nil)

// StatusError 状态异常的错误，常用语 rpc response 的校验
type StatusError struct {
	Code int64
}

func (s *StatusError) Error() string {
	return "invalid status " + strconv.FormatInt(s.Code, 10)
}

func (s *StatusError) ErrCode() int64 {
	return s.Code
}

type TemporaryFailure interface {
	Temporary() bool
	error
}

func IsTemporary(err error) bool {
	var ae TemporaryFailure
	if errors.As(err, &ae) {
		return ae.Temporary()
	}
	return false
}

func WithTemporary(err error, temp bool) error {
	return &temporaryError{
		err:  err,
		temp: temp,
	}
}

var _ TemporaryFailure = (*temporaryError)(nil)
var _ error = (*temporaryError)(nil)

type temporaryError struct {
	err  error
	temp bool
}

func (t *temporaryError) Temporary() bool {
	return t.temp
}

func (t *temporaryError) Error() string {
	return t.err.Error()
}

func (t *temporaryError) Unwrap() error {
	return t.err
}
