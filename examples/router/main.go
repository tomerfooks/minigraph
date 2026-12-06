// Command router shows routing by intent: a classify node writes an intent into
// the state, and a router sends the run to the specialist for that intent.
// This is LangGraph's add_conditional_edges with a path map, written as a Go
// map and a function. The classifier is a keyword match standing in for a
// cheap model call, so the example runs offline.
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/tomerfooks/minigraph"
)

type State struct {
	Question string
	Intent   string // set by classify
	Answer   string // set by a specialist
}

// keywords is the whole classifier. In production this is one small model call
// that returns a label from a fixed list.
var keywords = map[string][]string{
	"billing": {"invoice", "refund", "charge", "price"},
	"tech":    {"error", "crash", "install", "timeout"},
}

func classify(_ context.Context, s State) (State, error) {
	q := strings.ToLower(s.Question)
	s.Intent = "unknown"
	for _, intent := range []string{"billing", "tech"} {
		for _, k := range keywords[intent] {
			if strings.Contains(q, k) {
				s.Intent = intent
				return s, nil
			}
		}
	}
	return s, nil
}

func billing(_ context.Context, s State) (State, error) {
	if strings.Contains(strings.ToLower(s.Question), "refund") {
		s.Answer = "Refunds go back to the original card within 5 business days."
	} else {
		s.Answer = "Prices include VAT; the invoice shows it as a separate line."
	}
	return s, nil
}

func tech(_ context.Context, s State) (State, error) {
	s.Answer = "Raise the client timeout to 30s and retry; the logs will show the slow call."
	return s, nil
}

func general(_ context.Context, s State) (State, error) {
	s.Answer = "We are open Sunday to Thursday, 9:00 to 18:00."
	return s, nil
}

// routes maps an intent to a node. Any intent not listed goes to general.
var routes = map[string]string{
	"billing": "billing",
	"tech":    "tech",
}

func build() (*minigraph.App[State], error) {
	return minigraph.New[State]().
		AddNode("classify", classify).
		AddNode("billing", billing).
		AddNode("tech", tech).
		AddNode("general", general).
		AddEdge(minigraph.Start, "classify").
		AddRouter("classify", func(_ context.Context, s State) (string, error) {
			if node, ok := routes[s.Intent]; ok {
				return node, nil
			}
			return "general", nil
		}).
		AddEdge("billing", minigraph.End).
		AddEdge("tech", minigraph.End).
		AddEdge("general", minigraph.End).
		Compile()
}

func main() {
	app, err := build()
	if err != nil {
		panic(err)
	}
	questions := []string{
		"I was charged twice, can I get a refund?",
		"The CLI shows a timeout error on upload.",
		"What are your opening hours?",
		"Does the price include VAT?",
	}
	for _, q := range questions {
		var path []string
		var final State
		for step, err := range app.Stream(context.Background(), State{Question: q}) {
			if err != nil {
				panic(err)
			}
			path = append(path, step.Node)
			final = step.State
		}
		fmt.Printf("Q: %s\n", q)
		fmt.Printf("   intent=%s route=%s\n", final.Intent, strings.Join(path, " → "))
		fmt.Printf("   A: %s\n", final.Answer)
	}
}
