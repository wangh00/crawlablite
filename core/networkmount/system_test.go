package networkmount

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMountHelperOutputIsBoundedAndConcurrent(t *testing.T) {
	var output boundedOutput
	var writers sync.WaitGroup
	for i := 0; i < 8; i++ {
		writers.Add(1)
		go func() {
			defer writers.Done()
			_, _ = output.Write([]byte(strings.Repeat("x", 4096)))
			_ = output.String()
		}()
	}
	writers.Wait()
	if len(output.String()) != 8192 {
		t.Fatal("helper output is not bounded", len(output.String()))
	}
}

func TestMountHelperSlotLimitHasBoundedWait(t *testing.T) {
	for i := 0; i < cap(commandSlots); i++ {
		commandSlots <- struct{}{}
	}
	defer func() {
		for i := 0; i < cap(commandSlots); i++ {
			<-commandSlots
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	started := time.Now()
	_, e := command(ctx, "must-not-be-executed")
	if ErrorCode(e) != "timeout" || time.Since(started) > time.Second {
		t.Fatal("exhausted helper slots waited indefinitely", e)
	}
}
