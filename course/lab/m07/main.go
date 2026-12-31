// Module 07: go run ./m07 <experiment>
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"syscall"
	"time"

	"lab/pick"
)

func main() {
	pick.Run(map[string]func(){
		"timeout": timeout,
		"tree":    tree,
		"sleep":   sleeper,
		"status":  status,
		"clock":   clock,
	})
}

// timeout: the server needs 2 seconds, the client allows 200 ms. Who notices what, and when?
func timeout() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
			fmt.Fprintln(w, "done")
		case <-r.Context().Done():
			fmt.Println("server: client went away:", r.Context().Err())
		}
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	start := time.Now()
	_, err := http.DefaultClient.Do(req)
	elapsed := time.Since(start).Round(100 * time.Millisecond)
	server.Close() // waits for the handler to finish so print order is deterministic
	fmt.Println("client:", elapsed, err)
	fmt.Println(errors.Is(err, context.DeadlineExceeded), ctx.Err())
}

// tree: which contexts are done after each cancel?
func tree() {
	root, cancelRoot := context.WithCancel(context.Background())
	session, cancelSession := context.WithCancel(root)
	request, cancelRequest := context.WithTimeout(session, time.Hour)
	defer cancelRequest()
	other, cancelOther := context.WithCancel(root)
	defer cancelOther()

	cancelSession()
	fmt.Println(root.Err(), "|", session.Err(), "|", request.Err(), "|", other.Err())

	cancelRoot()
	fmt.Println(root.Err(), "|", other.Err())

	<-request.Done()
	deadline, ok := request.Deadline()
	fmt.Println(ok, time.Until(deadline) > 59*time.Minute)
}

// sleep waits for d, or until ctx is done. No HTTP anywhere.
func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

// sleeper: how long does the 5 second sleep take, and what does it return?
func sleeper() {
	ctx, cancel := context.WithCancelCause(context.Background())
	go func() {
		time.Sleep(300 * time.Millisecond)
		cancel(errors.New("!quit"))
	}()
	start := time.Now()
	err := sleep(ctx, 5*time.Second)
	fmt.Println(time.Since(start).Round(100*time.Millisecond), "|", err, "|", ctx.Err())
}

// status: which of the two requests returns an error?
func status() {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	resp, err := http.Get(server.URL)
	fmt.Println(err)
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("%d %q %q\n", resp.StatusCode, resp.Status, body)

	_, err = http.Get("http://127.0.0.1:1/")
	fmt.Printf("%T: %v\n", err, err)
	var urlErr *url.Error
	fmt.Println(errors.As(err, &urlErr), errors.Is(err, syscall.ECONNREFUSED))
}

// clock: one minute after 01:59 on the night the clocks change.
func clock() {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		fmt.Println("no time zone database:", err)
		return
	}
	t := time.Date(2026, time.March, 29, 1, 59, 0, 0, berlin)
	later := t.Add(time.Minute)
	fmt.Println(t.Format("15:04"), later.Format("15:04 MST"), later.Sub(t))
	fmt.Println(t.Format(time.RFC3339), t.UTC().Format(time.RFC3339))
	fmt.Println(t.Equal(t.UTC()), t == t.UTC())
	fmt.Println(time.Now().String())
}
