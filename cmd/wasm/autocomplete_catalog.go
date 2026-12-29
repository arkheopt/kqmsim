//go:build !codeanalysis && js && wasm

package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/genshinsim/gcsim/pkg/catalog"
	"github.com/genshinsim/gcsim/pkg/shortcut"
)

// Export exactly the spellings recognized by this build's GCSL parser.
// Shared keys group aliases. The UI compares weapon classes as opaque IDs.
func init() {
	js.Global().Set("autocompleteCatalog", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		type entry struct {
			Key   string `json:"key"`
			Class int32  `json:"class,omitempty"`
		}
		index := map[string]map[string]entry{"character": {}, "weapon": {}, "artifact": {}}
		for name, k := range shortcut.CharNameToKey {
			index["character"][name] = entry{Key: k.String(), Class: int32(catalog.CharacterMap[k].GetWeaponClass())}
		}
		for name, k := range shortcut.WeaponNameToKey {
			index["weapon"][name] = entry{Key: k.String(), Class: int32(catalog.WeaponMap[k].GetWeaponClass())}
		}
		for name, k := range shortcut.SetNameToKey {
			index["artifact"][name] = entry{Key: k.String()}
		}
		data, err := json.Marshal(index)
		if err != nil {
			return marshal(err)
		}
		return string(data)
	}))
}
