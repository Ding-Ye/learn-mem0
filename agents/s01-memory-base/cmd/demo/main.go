// demo exercises the s01 in-memory store: add, list, update, history.
package main

import (
	"encoding/json"
	"fmt"

	memory "github.com/Ding-Ye/learn-mem0/agents/s01-memory-base"
)

func main() {
	s := memory.New()
	id := s.Add("user prefers oat milk", memory.Scope{UserID: "alice"}, map[string]any{"source": "chat"})
	s.Add("user is allergic to peanuts", memory.Scope{UserID: "alice"}, nil)
	s.Add("works at acme corp", memory.Scope{UserID: "bob"}, nil)

	fmt.Println("== alice's memories ==")
	dump(s.GetAll(memory.Scope{UserID: "alice"}))

	_ = s.Update(id, "user prefers oat milk, allergic to soy")
	fmt.Println("\n== history for", id, "==")
	hist, _ := s.History(id)
	dump(hist)
}

func dump(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}
