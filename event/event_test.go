package event

import (
	"context"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

func TestEventSubscribeEmit(t *testing.T) {
	expect := 1
	ctx, cancel := context.WithCancel(context.Background())
	Subscribe("foo.a", func(_ context.Context, event any) {
		defer cancel()
		value, ok := event.(int)
		if !ok {
			t.Errorf("expected int got %v", reflect.TypeOf(event))
		}
		if value != 1 {
			t.Errorf("expected %d got %d", expect, value)
		}
	})
	Emit("foo.a", expect)
	<-ctx.Done()
}

func TestUnsubscribe(t *testing.T) {
	sub := Subscribe("foo.b", func(_ context.Context, _ any) {})
	Unsubscribe(sub)
	if _, ok := stream.subs["foo.b"]; ok {
		t.Errorf("expected topic foo.bar to be deleted")
	}
}

func TestEmitWithRetryRetriesOnPanic(t *testing.T) {
	topic := "foo.retry"
	var attempts atomic.Int32
	done := make(chan struct{}, 1)
	Subscribe(topic, func(_ context.Context, _ any) {
		if attempts.Add(1) == 1 {
			panic("transient failure")
		}
		done <- struct{}{}
	})

	EmitWithRetry(topic, 42, 3, 10*time.Millisecond)

	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("expected retry to succeed within timeout")
	}

	if got := attempts.Load(); got != 2 {
		t.Fatalf("expected 2 attempts, got %d", got)
	}
}

func BenchmarkEmit(b *testing.B) {
	done := make(chan struct{}, 1)
	Subscribe("bench.emit", func(_ context.Context, _ any) {
		select {
		case done <- struct{}{}:
		default:
		}
	})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Emit("bench.emit", i)
	}
	<-done
}

func BenchmarkEmitWithRetry(b *testing.B) {
	Subscribe("bench.retry", func(_ context.Context, _ any) {})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		EmitWithRetry("bench.retry", i, 0, 0)
	}
}

func TestStopAndStats(t *testing.T) {
	stats := GetStats()
	if stats.Workers != workerPoolSize {
		t.Fatalf("expected %d workers, got %d", workerPoolSize, stats.Workers)
	}
}

func TestStreamLifecycle(t *testing.T) {
	e := newStream()
	handled := make(chan struct{}, 1)
	e.subscribe("foo.lifecycle", func(_ context.Context, _ any) {
		handled <- struct{}{}
	})
	e.emit("foo.lifecycle", 1)

	select {
	case <-handled:
	case <-time.After(time.Second):
		t.Fatal("handler did not run: workers failed to start")
	}

	e.stop()

	// stop already waited for the workers; Wait must return immediately.
	e.wg.Wait()
}

func TestStopWaitsForInflightHandler(t *testing.T) {
	e := newStream()
	entered := make(chan struct{})
	release := make(chan struct{})
	e.subscribe("foo.inflight", func(_ context.Context, _ any) {
		close(entered)
		<-release
	})
	e.emit("foo.inflight", 1)

	<-entered

	stopped := make(chan struct{})
	go func() {
		e.stop()
		close(stopped)
	}()

	select {
	case <-stopped:
		t.Fatal("stop returned while a handler was still running")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("stop did not return after the handler finished")
	}
}

func TestEmitDropsWhenQueueFull(t *testing.T) {
	e := &eventStream{
		subs:    make(map[string][]Subscription),
		eventch: make(chan event, 1),
	}
	e.emitWithRetry("foo.drop", 1, 0, 0)
	e.emitWithRetry("foo.drop", 2, 0, 0)

	e.mu.RLock()
	dropped := e.dropped
	e.mu.RUnlock()
	if dropped != 1 {
		t.Fatalf("expected 1 dropped event, got %d", dropped)
	}
}
