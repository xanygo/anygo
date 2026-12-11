package xprocess

import (
	"os/exec"
	"testing"

	"github.com/xanygo/anygo/xt"
)

func TestStart(t *testing.T) {
	t.Run("case 1", func(t *testing.T) {
		gc := exec.Command("go", "version")
		opt := Option{
			HideWindow:      true,
			KillWithParent:  true,
			NewProcessGroup: true,
		}
		err := Start(gc, opt)
		xt.NoError(t, err)
	})
}
