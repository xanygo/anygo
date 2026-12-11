//go:build !windows && !linux && !darwin

package xpower

func executePlatform(opts Option) error {
	return ErrUnsupported
}
