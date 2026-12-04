//  Copyright(C) 2024 github.com/hidu  All Rights Reserved.
//  Author: hidu <duv123+git@gmail.com>
//  Date: 2024-09-03

package xcfg

import (
	"context"
	"fmt"
	"io/fs"
	"sync/atomic"

	"github.com/xanygo/anygo/xenc"
)

var defaultCfg atomic.Pointer[Configure]

func init() {
	defaultCfg.Store(NewDefault())
}

// Default 默认的 Configure 实例
func Default() *Configure {
	return defaultCfg.Load()
}

func SetDefault(cfg *Configure) (old *Configure) {
	return defaultCfg.Swap(cfg)
}

// Parse 解析配置，配置文件默认认为在 conf/ 目录下,
// 如 有 conf/abc.toml ，则 path = "abc.toml"
func Parse(path string, obj any) error {
	return Default().Parse(path, obj)
}

// MustParse 调用 Parse，若返回 err != nil 则 panic
func MustParse(path string, obj any) {
	if err := Parse(path, obj); err != nil {
		panic(fmt.Errorf("parser %q: %w", path, err))
	}
}

// ParseBytes 解析 bytes 内容的配置
// ext: 文件后缀，如.json、.toml
func ParseBytes(ext string, content []byte, obj any) error {
	return Default().ParseBytes(ext, content, obj)
}

// MustParseBytes 调用 ParseBytes，若返回 err!=ni 则 panic
func MustParseBytes(ext string, content []byte, obj any) {
	if err := ParseBytes(ext, content, obj); err != nil {
		panic(err)
	}
}

// Exists 判断配置文件是否存在
//
// path: 配置文件路径，可以是绝对路径，也可以是相对于 ConfDir 的相对路径。
// 文件后缀是可选的，当查找文件不存在时，会添加上支持的后缀依次去判断。
// 如 Exists("app.toml") 会补充为 完整路径 {ConfDir}/app.json、{ConfDir}/app.xml 等去判断
func Exists(path string) bool {
	return Default().Exists(path)
}

// Glob 根据文件匹配模式查找文件
func Glob(pattern string) ([]string, error) {
	return Default().Glob(pattern)
}

// GlobAs 根据文件匹配模式查找文件，并将每个匹配文件的路径及解析后的对象传递给回调函数
//
//	pattern：文件匹配模式，支持 filepath.Glob 的匹配语法。
//	callback：每找到一个匹配文件时调用的回调函数。
//	- fp：匹配文件的路径。
//	- obj：解析后的文件内容，类型为泛型 T。
func GlobAs[T any](pattern string, callback func(fp string, obj T) error) error {
	return Default().GlobAs(pattern, callback)
}

// WithDecoder 注册一个解析器
//
// ext: 文件后缀，如 .json
func WithDecoder(ext string, fn xenc.Unmarshaler) error {
	return Default().WithDecoder(ext, fn)
}

// MustWithDecoder 注册一个解析器，若返回的 err!=nil 则 panic
//
// ext: 文件后缀，如 .yml
func MustWithDecoder(ext string, fn xenc.Unmarshaler) {
	Default().MustWithDecoder(ext, fn)
}

// WithHook 注册辅助类 / Hook
func WithHook(hooks ...Hook) error {
	return Default().WithHook(hooks...)
}

// MustWithHook 注册一个辅助类，若失败会 panic
func MustWithHook(hooks ...Hook) {
	Default().MustWithHook(hooks...)
}

// CloneWithContext （全局）返回新的对象,并设置新的 ctx
func CloneWithContext(ctx context.Context) *Configure {
	return Default().CloneWithContext(ctx)
}

// CloneWithHook （全局）返回新的对象,并注册 Hook
func CloneWithHook(hooks ...Hook) *Configure {
	return Default().CloneWithHook(hooks...)
}

func CloneWithFS(fsys fs.FS) *Configure {
	return Default().CloneWithFS(fsys)
}
