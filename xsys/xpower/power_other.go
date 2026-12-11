//go:build !windows && !linux && !darwin

package xpower

func executePlatform(opts Options) error {
	return ErrUnsupported
}
