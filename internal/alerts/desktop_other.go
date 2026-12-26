//go:build !windows

package alerts

import "context"

const supported = false

func Notify(context.Context, string) bool { return false }
