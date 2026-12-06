// Command memory shows multi-turn chat memory: the message history lives in
// the state, and each user gets a thread. A turn loads the thread's last
// checkpoint, appends the new message, saves it under Start, and runs the
// thread again. This is LangGraph's thread_id + checkpointer, with the
// Checkpointer's two methods in plain view. The model is scripted so the
// example runs offline.
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/tomerfooks/minigraph"
)

type Message struct {
	Role string // "user" or "model"
	Text string
}

type State struct {
	Messages []Message
}

// chat is the model node. It reads the whole history, so it can answer with
// facts from earlier turns.
func chat(_ context.Context, s State) (State, error) {
	last := strings.ToLower(s.Messages[len(s.Messages)-1].Text)
	name := ""
	for _, m := range s.Messages {
		if i := strings.Index(m.Text, "my name is "); m.Role == "user" && i >= 0 {
			name = strings.TrimSuffix(m.Text[i+len("my name is "):], ".")
		}
	}
	var reply string
	switch {
	case strings.Contains(last, "my name is"):
		reply = "Nice to meet you, " + name + "."
	case strings.Contains(last, "my name?") && name != "":
		reply = fmt.Sprintf("Your name is %s. This thread has %d messages so far.", name, len(s.Messages))
	case strings.Contains(last, "my name?"):
		reply = "You have not told me your name yet."
	default:
		reply = "Hello. What should I call you?"
	}
	s.Messages = append(s.Messages, Message{Role: "model", Text: reply})
	return s, nil
}

func build() (*minigraph.App[State], error) {
	return minigraph.New[State]().
		AddNode("chat", chat).
		AddEdge(minigraph.Start, "chat").
		AddEdge("chat", minigraph.End).
		Compile()
}

// turn sends one user message on a thread. A finished thread does not run
// again on its own, so the new message is saved as a fresh checkpoint at
// Start: the run routes into chat with the full history.
func turn(ctx context.Context, app *minigraph.App[State], saver minigraph.Checkpointer[State], thread, text string) (string, error) {
	cp, _, err := saver.Load(ctx, thread) // a new thread loads the zero State
	if err != nil {
		return "", err
	}
	s := cp.State
	s.Messages = append(s.Messages, Message{Role: "user", Text: text})
	if err := saver.Save(ctx, thread, minigraph.Step[State]{Node: minigraph.Start, State: s}); err != nil {
		return "", err
	}
	final, err := app.InvokeThread(ctx, saver, thread, State{})
	if err != nil {
		return "", err
	}
	return final.Messages[len(final.Messages)-1].Text, nil
}

func main() {
	app, err := build()
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	saver := &minigraph.MemorySaver[State]{}
	script := []struct{ thread, text string }{
		{"alice", "Hi, my name is Alice."},
		{"bob", "Hello."},
		{"alice", "What's my name?"},
		{"bob", "What's my name?"},
		{"bob", "OK, my name is Bob."},
		{"bob", "What's my name?"},
	}
	for _, t := range script {
		reply, err := turn(ctx, app, saver, t.thread, t.text)
		if err != nil {
			panic(err)
		}
		fmt.Printf("[%s] user:  %s\n", t.thread, t.text)
		fmt.Printf("[%s] model: %s\n", t.thread, reply)
	}
	for _, thread := range []string{"alice", "bob"} {
		cp, _, _ := saver.Load(ctx, thread)
		fmt.Printf("thread %q: %d messages, last step %q\n", thread, len(cp.State.Messages), cp.Node)
	}
}
