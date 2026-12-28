// Package middleware contains small native Telego middleware helpers.
package middleware

import (
	"fmt"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
)

// Recover converts a handler panic into a dispatch failure. The ingress decides
// acknowledgement. The panic value is not logged because it can contain secrets.
func Recover(ctx *telegohandler.Context, update telego.Update) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("telegram handler panic (%T)", v)
		}
	}()
	return ctx.Next(update)
}
