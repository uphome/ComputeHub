package alerts

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestWindowsNotification(t *testing.T) {
	if os.Getenv("COMPUTEHUB_TEST_DESKTOP") != "1" {
		t.Skip("opt in on an interactive Windows desktop")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if !Notify(ctx, "测试通知 · ComputeHub 桌面提醒") {
		t.Fatal("Shell did not accept notification")
	}
}
