namespace GoLean.Encoding.Json

/-- The owner identifies the embedded decoder state in the heap.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/export.go#L57-L58 -/
def exportDecoder (owner : Option Nat) : Except Unit Nat :=
  match owner with
  | none => .error ()
  | some id => .ok id

theorem exportDecoder_sameState (a b : Nat) :
    exportDecoder (some a) = exportDecoder (some b) ↔ a = b := by
  simp [exportDecoder]

end GoLean.Encoding.Json
