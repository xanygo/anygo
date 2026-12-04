//  Copyright(C) 2024 github.com/hidu  All Rights Reserved.
//  Author: hidu <duv123+git@gmail.com>
//  Date: 2024-09-03

package xcfg

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xanygo/anygo/xattr"
	"github.com/xanygo/anygo/xenc"
	"github.com/xanygo/anygo/xenc/xcodec"
	"github.com/xanygo/anygo/xvld"
)

// NewDefault 创建一个新的配置解析实例
// 会注册默认的配置解析方法和辅助方法
func NewDefault() *Configure {
	cfg := &Configure{
		decoders: make(map[string]xenc.Unmarshaler, len(defaultDecoders)),
	}
	for _, pair := range defaultDecoders {
		if err := cfg.WithDecoder(pair.Name, pair.Fn); err != nil {
			panic(fmt.Sprintf("WithParser(%q) err=%s", pair.Name, err))
		}
	}

	for _, h := range defaultHooks {
		if err := cfg.WithHook(h); err != nil {
			panic(fmt.Sprintf("RegisterInterceptor(%q) err=%s", h.Name(), err))
		}
	}
	return cfg
}

type Configure struct {
	fs        fs.FS
	ctx       context.Context
	validator xvld.StructValidator
	decoders  map[string]xenc.Unmarshaler
	exts      []string // 支持的文件后缀，如 []string{".json",".toml"}
	hooks     hooks
}

func (c *Configure) getFs(filename string) fs.FS {
	if c.isLocalFileName(filename) {
		return localFS{}
	}
	if c.fs != nil {
		return c.fs
	}
	return os.DirFS(xattr.ConfDir())
}

func (c *Configure) Parse(filename string, obj any) error {
	return c.parserFSFile(c.getFs(filename), filename, obj)
}

func (c *Configure) isLocalFileName(filename string) bool {
	if strings.HasPrefix(filename, "./") || strings.HasPrefix(filename, "../") || filepath.IsAbs(filename) {
		return true
	}
	if c.fs != nil {
		return false
	}
	// 只有在 c.fs 为 nil 才判断是否是本地文件
	info, err := os.Stat(filename)
	return err == nil && !info.IsDir()
}

func (c *Configure) parserFSFile(fsys fs.FS, filename string, obj any) error {
	filename = filepath.ToSlash(filename)
	filename2, ext, err := c.realFilename(fsys, filename)
	if err != nil {
		return fmt.Errorf("parserFSFile %q, %w", filename, err)
	}
	content, err := fs.ReadFile(fsys, filename2)
	if err != nil {
		return fmt.Errorf("readFile %q, %w", filename2, err)
	}
	return c.parseBytes(filename2, ext, content, obj)
}

func (c *Configure) realFilename(fsys fs.FS, filename string) (realname string, ext string, err error) {
	fileExt := path.Ext(filename)
	info, err1 := fs.Stat(fsys, filename)

	if err1 == nil && !info.IsDir() {
		return filename, fileExt, nil
	}

	notExist := err1 != nil && errors.Is(err1, fs.ErrNotExist)
	isDir := err1 == nil && info.IsDir()

	// fileExt == "" 是为了兼容存在同名目录的情况
	if (notExist || isDir || fileExt == "") && !slices.Contains(c.exts, fileExt) {
		for _, ext := range c.exts {
			tmpName := filename + ext
			info2, err2 := fs.Stat(fsys, tmpName)
			if err2 == nil && !info2.IsDir() {
				return tmpName, ext, nil
			}
		}
	}
	if err1 != nil {
		return "", "", err1
	}
	return "", "", fmt.Errorf("cannot get real filename for %q", filename)
}

func (c *Configure) context() context.Context {
	if c.ctx == nil {
		return context.Background()
	}
	return c.ctx
}

func (c *Configure) ParseBytes(ext string, content []byte, obj any) error {
	return c.parseBytes("", ext, content, obj)
}

func (c *Configure) parseBytes(filename string, fileExt string, content []byte, obj any) error {
	parser, hasParser := c.decoders[fileExt]
	if len(fileExt) == 0 || !hasParser {
		err1 := fmt.Errorf("fileExt %q is not supported yet", fileExt)
		if filename == "" {
			return err1
		}
		return fmt.Errorf("cannot parser %q: %w", filename, err1)
	}

	p := &HookParam{
		FileExt:  fileExt,
		Cfg:      c,
		FilePath: filename,
		Content:  content,
	}

	contentNew, errHook := c.hooks.Execute(c.context(), p)

	if errHook != nil {
		return errHook
	}

	if errParser := xcodec.Unmarshal(parser, contentNew, obj); errParser != nil {
		return fmt.Errorf("%w, config content=\n%s", errParser, string(contentNew))
	}

	return xvld.ValidateWith(c.validator, obj)
}

func (c *Configure) Exists(filename string) bool {
	fsys := c.getFs(filename)
	fp, _, err := c.realFilename(fsys, filename)
	if err != nil {
		return false
	}

	info, err := fs.Stat(fsys, fp)
	if err == nil && !info.IsDir() {
		return true
	}
	return false
}

func (c *Configure) GlobAs[T any](pattern string, callback func(fp string, obj T) error) error {
	fsys := c.getFs(pattern)
	matches, err := fs.Glob(fsys, pattern)
	if len(matches) == 0 || err != nil {
		return err
	}
	for _, fp := range matches {
		var zero T
		if err = c.parserFSFile(fsys, fp, &zero); err != nil {
			return err
		}
		if err = callback(fp, zero); err != nil {
			return err
		}
	}
	return nil
}

func (c *Configure) Glob(pattern string) ([]string, error) {
	fsys := c.getFs(pattern)
	return fs.Glob(fsys, pattern)
}

func (c *Configure) Stat(filename string) (fs.FileInfo, error) {
	fsys := c.getFs(filename)
	return fs.Stat(fsys, filename)
}

func (c *Configure) WithDecoder(ext string, fn xcodec.Unmarshaler) error {
	if c.decoders == nil {
		c.decoders = make(map[string]xcodec.Unmarshaler, len(defaultDecoders))
	}
	if _, has := c.decoders[ext]; has {
		return fmt.Errorf("parser=%q already exists", ext)
	}
	c.decoders[ext] = fn
	c.exts = append(c.exts, ext)
	return nil
}

func (c *Configure) MustWithDecoder(ext string, fn xcodec.Unmarshaler) {
	if err := c.WithDecoder(ext, fn); err != nil {
		panic(err)
	}
}

// WithHook 注册新的 Hook，若出现重名会注册失败
func (c *Configure) WithHook(hooks ...Hook) error {
	for _, h := range hooks {
		if err := c.hooks.Add(h); err != nil {
			return err
		}
	}
	return nil
}

// MustWithHook 注册新的 Hook, 若出现重名等异常情况会 panic
func (c *Configure) MustWithHook(hooks ...Hook) {
	if err := c.WithHook(hooks...); err != nil {
		panic(err)
	}
}

func (c *Configure) Clone() *Configure {
	return &Configure{
		fs:        c.fs,
		decoders:  maps.Clone(c.decoders),
		exts:      slices.Clone(c.exts),
		validator: c.validator,
		hooks:     slices.Clone(c.hooks),
	}
}

func (c *Configure) CloneWithContext(ctx context.Context) *Configure {
	c1 := c.Clone()
	c1.ctx = ctx
	return c1
}

func (c *Configure) CloneWithHook(hooks ...Hook) *Configure {
	c1 := c.Clone()
	for _, h := range hooks {
		c1.MustWithHook(h)
	}
	return c1
}

func (c *Configure) CloneWithFS(fsys fs.FS) *Configure {
	c1 := c.Clone()
	c1.fs = fsys
	return c1
}

var _ fs.FS = localFS{}

type localFS struct{}

func (l localFS) Open(name string) (fs.File, error) {
	return os.Open(name)
}
