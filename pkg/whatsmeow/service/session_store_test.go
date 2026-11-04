package whatsmeow_service

import (
	"sync"
	"sync/atomic"
	"testing"

	"go.mau.fi/whatsmeow/store/sqlstore"
)

func TestSessionStoreStateCreatesOneSharedContainer(t *testing.T) {
	var calls atomic.Int32
	want := &sqlstore.Container{}
	state := &sessionStoreState{create: func() (*sqlstore.Container, error) {
		calls.Add(1)
		return want, nil
	}}

	const workers = 32
	results := make(chan *sqlstore.Container, workers)
	var group sync.WaitGroup
	group.Add(workers)

	for range workers {
		go func() {
			defer group.Done()
			got, err := state.get()
			if err != nil {
				t.Errorf("get() error = %v", err)
				return
			}
			results <- got
		}()
	}

	group.Wait()
	close(results)

	for got := range results {
		if got != want {
			t.Fatalf("get() returned a different container")
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("container factory called %d times, want 1", got)
	}
}

func TestSessionStoreStateRetriesAfterCreationFailure(t *testing.T) {
	var calls atomic.Int32
	want := &sqlstore.Container{}
	state := &sessionStoreState{create: func() (*sqlstore.Container, error) {
		if calls.Add(1) == 1 {
			return nil, errSessionStoreTest
		}
		return want, nil
	}}

	if _, err := state.get(); err == nil {
		t.Fatal("first get() error = nil, want failure")
	}
	got, err := state.get()
	if err != nil {
		t.Fatalf("second get() error = %v", err)
	}
	if got != want {
		t.Fatal("second get() returned a different container")
	}
}

type sessionStoreTestError struct{}

func (sessionStoreTestError) Error() string { return "session store test error" }

var errSessionStoreTest = sessionStoreTestError{}
