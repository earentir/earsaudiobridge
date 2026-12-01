//go:build !windows

package panel

import "github.com/gogpu/gogpu"

func applySystemCaption(*gogpu.App) {}
