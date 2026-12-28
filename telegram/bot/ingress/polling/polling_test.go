package polling

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mymmrac/telego"
)

type fakeClient struct{ requests []int }

func (f *fakeClient) GetUpdates(_ context.Context, p *telego.GetUpdatesParams) ([]telego.Update, error) {
	f.requests = append(f.requests, p.Offset)
	var batch []telego.Update
	for _, id := range []int{201, 202, 203} {
		if id >= p.Offset {
			batch = append(batch, telego.Update{UpdateID: id})
		}
	}
	return batch, nil
}

func TestFailedUpdateDoesNotConfirmLaterBatch(t *testing.T) {
	f := &fakeClient{}
	fail := errors.New("db abort")
	var seen []int
	first := true
	dispatch := func(_ context.Context, u telego.Update) error {
		seen = append(seen, u.UpdateID)
		if u.UpdateID == 202 && first {
			first = false
			return fail
		}
		return nil
	}
	next, id, err := pollOnce(t.Context(), f, dispatch, telego.GetUpdatesParams{}, 0)
	if next != 202 || id != 202 || !errors.Is(err, fail) {
		t.Fatalf("next=%d id=%d err=%v", next, id, err)
	}
	next, id, err = pollOnce(t.Context(), f, dispatch, telego.GetUpdatesParams{}, next)
	if next != 204 || id != 0 || err != nil {
		t.Fatalf("next=%d id=%d err=%v", next, id, err)
	}
	next, id, err = pollOnce(t.Context(), f, dispatch, telego.GetUpdatesParams{}, next)
	if next != 204 || id != 0 || err != nil {
		t.Fatal(next, id, err)
	}
	if !reflect.DeepEqual(f.requests, []int{0, 202, 204}) || !reflect.DeepEqual(seen, []int{201, 202, 202, 203}) {
		t.Fatalf("requests=%v seen=%v", f.requests, seen)
	}
}

func TestRunCancelsBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f := &fakeClient{}
	err := Run(ctx, f, func(context.Context, telego.Update) error { return errors.New("injected") }, Options{InitialBackoff: time.Hour, MaxBackoff: time.Hour, OnError: func(context.Context, int, error) { cancel() }})
	if !errors.Is(err, context.Canceled) || !reflect.DeepEqual(f.requests, []int{0}) {
		t.Fatalf("err=%v requests=%v", err, f.requests)
	}
}

type deadlineClient struct{ t *testing.T }

func (c deadlineClient) GetUpdates(ctx context.Context, p *telego.GetUpdatesParams) ([]telego.Update, error) {
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) <= time.Duration(p.Timeout)*time.Second {
		c.t.Error("HTTP request needs a deadline beyond the Telegram long-poll timeout")
	}
	return nil, nil
}
func TestGetUpdatesHasDeadline(t *testing.T) {
	_, _, err := pollOnce(context.Background(), deadlineClient{t}, func(context.Context, telego.Update) error { return nil }, telego.GetUpdatesParams{Timeout: 2}, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCancelInFlightLongPoll(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer server.Close()
	defer close(release)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	bot, err := telego.NewBot("123456:"+strings.Repeat("x", 35), telego.WithAPIServer(server.URL), telego.WithHTTPClient(server.Client()), telego.WithDiscardLogger())
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, bot, func(context.Context, telego.Update) error { return nil }, Options{TimeoutSeconds: 30})
	}()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("poll request did not reach local HTTP API")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("long poll did not cancel promptly")
	}
}

func TestDispatchBatchApplicationOwnedLoop(t *testing.T) {
	failure := errors.New("application admission failed")
	page := []telego.Update{{UpdateID: 3}, {UpdateID: 1}, {UpdateID: 2}}
	var seen []int
	next, id, err := DispatchBatch(t.Context(), func(_ context.Context, u telego.Update) error {
		seen = append(seen, u.UpdateID)
		if u.UpdateID == 2 {
			return failure
		}
		return nil
	}, page, 0)
	if next != 2 || id != 2 || !errors.Is(err, failure) || !reflect.DeepEqual(seen, []int{1, 2}) {
		t.Fatalf("next=%d failed=%d err=%v seen=%v", next, id, err, seen)
	}
	if page[0].UpdateID != 3 {
		t.Fatal("caller page mutated")
	}
}
