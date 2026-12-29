//go:build !codeanalysis && js && wasm

package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/genshinsim/gcsim/pkg/autocomplete"
)

// Each editor worker owns exactly one session. Registration is isolated from
// the normal simulation entry points and allocates no core until first use.
func init() {
	var session autocomplete.Session
	js.Global().Set("autocompleteBatch", js.FuncOf(func(_ js.Value, args []js.Value) any {
		var req autocomplete.Request
		if err := json.Unmarshal([]byte(args[0].String()), &req); err != nil {
			return marshal(err)
		}
		res, err := session.Check(req)
		if err != nil {
			return marshal(err)
		}
		out, err := json.Marshal(res)
		if err != nil {
			return marshal(err)
		}
		return string(out)
	}))
}
