// Command resilience shows retries, timeouts, and fallbacks composed from
// outside the engine. MiniGraph has no retry policy; a node is a function, so
// a policy is a function that takes a node and returns a node. Three wrappers
// below cover the usual cases. The last part shows the engine's own retry: a
// failed run yields the last completed step, and resuming it re-runs only the
// node that failed. The models are scripted so the example runs offline.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tomerfooks/minigraph"
)

type State struct {
	Question  string
	Draft     string
	Summary   string
	Published bool
}

// retry calls node up to n times. It waits backoff before the second
// attempt and doubles the wait each time after. If every attempt fails it
// returns the input state and the last error, so the engine sees a plain
// failure.
func retry[S any](n int, backoff time.Duration, node minigraph.Node[S]) minigraph.Node[S] {
	return func(ctx context.Context, s S) (S, error) {
		var err error
		wait := backoff
		for i := 0; i < n; i++ {
			if i > 0 {
				select {
				case <-time.After(wait):
				case <-ctx.Done():
					return s, ctx.Err()
				}
				wait *= 2
			}
			var out S
			if out, err = node(ctx, s); err == nil {
				return out, nil
			}
		}
		return s, err
	}
}

// within gives node a deadline. The node must watch ctx; a model client
// does that for you when you pass ctx to the request.
func within[S any](d time.Duration, node minigraph.Node[S]) minigraph.Node[S] {
	return func(ctx context.Context, s S) (S, error) {
		ctx, cancel := context.WithTimeout(ctx, d)
		defer cancel()
		return node(ctx, s)
	}
}

// fallback runs backup with the original state when primary fails.
func fallback[S any](primary, backup minigraph.Node[S]) minigraph.Node[S] {
	return func(ctx context.Context, s S) (S, error) {
		if out, err := primary(ctx, s); err == nil {
			return out, nil
		}
		return backup(ctx, s)
	}
}

// flakyModel is rate-limited twice, then answers.
func flakyModel() minigraph.Node[State] {
	calls := 0
	return func(_ context.Context, s State) (State, error) {
		calls++
		if calls <= 2 {
			fmt.Printf("  draft attempt %d: 429 rate limited\n", calls)
			return s, errors.New("429 rate limited")
		}
		fmt.Printf("  draft attempt %d: ok\n", calls)
		s.Draft = "Wrap the node: retry, timeout, and fallback are each a few lines of Go."
		return s, nil
	}
}

// bigModel never answers in time. It waits for ctx like a real client would.
func bigModel(ctx context.Context, s State) (State, error) {
	select {
	case <-time.After(time.Second):
		s.Summary = "big model summary"
		return s, nil
	case <-ctx.Done():
		fmt.Printf("  big model: %v\n", ctx.Err())
		return s, ctx.Err()
	}
}

// smallModel is the backup: faster, shorter answer.
func smallModel(_ context.Context, s State) (State, error) {
	fmt.Println("  small model: ok")
	s.Summary = "Policies wrap nodes."
	return s, nil
}

// store fails the first write and succeeds after.
func store() minigraph.Node[State] {
	down := true
	return func(_ context.Context, s State) (State, error) {
		if down {
			down = false
			fmt.Println("  publish: store unavailable")
			return s, errors.New("store unavailable")
		}
		fmt.Println("  publish: ok")
		s.Published = true
		return s, nil
	}
}

func build() (*minigraph.App[State], error) {
	return minigraph.New[State]().
		AddNode("draft", retry(3, 5*time.Millisecond, flakyModel())).
		AddNode("summarize", fallback(
			within(20*time.Millisecond, bigModel),
			within(20*time.Millisecond, smallModel),
		)).
		AddNode("publish", store()).
		AddEdge(minigraph.Start, "draft").
		AddEdge("draft", "summarize").
		AddEdge("summarize", "publish").
		AddEdge("publish", minigraph.End).
		Compile()
}

func main() {
	app, err := build()
	if err != nil {
		panic(err)
	}
	ctx := context.Background()

	var last minigraph.Step[State]
	for step, err := range app.Stream(ctx, State{Question: "how do I retry a model call in Go?"}) {
		last = step
		if err != nil {
			fmt.Printf("run failed: %v\n", err)
			fmt.Printf("checkpoint: after %q\n", step.Node)
			break
		}
		fmt.Printf("step %s done\n", step.Node)
	}

	fmt.Println("resume from the checkpoint:")
	final, err := app.InvokeFrom(ctx, last)
	if err != nil {
		panic(err)
	}
	fmt.Printf("published=%v summary=%q\n", final.Published, final.Summary)
}
