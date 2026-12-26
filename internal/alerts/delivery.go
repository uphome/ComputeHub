package alerts

import (
	"context"
	"fmt"
	"time"
)

// Run groups simultaneous events into one local notification.
func (c *Center) Run(ctx context.Context, deliver func(context.Context, string) bool) {
	if !c.View().Available {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case text := <-c.send:
			count := 1
			timer := time.NewTimer(600 * time.Millisecond)
		collect:
			for {
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-c.send:
					count++
				case <-timer.C:
					break collect
				}
			}
			if count > 1 {
				text += fmt.Sprintf("（共 %d 条，详见看板）", count)
			}
			ok := deliver(ctx, text)
			c.mu.Lock()
			if !ok {
				c.state.Warning = "Windows 未接受通知，请检查系统通知设置"
				c.state.Revision++
			} else if c.state.Warning == "Windows 未接受通知，请检查系统通知设置" {
				c.state.Warning = ""
				c.state.Revision++
			}
			c.mu.Unlock()
		}
	}
}
