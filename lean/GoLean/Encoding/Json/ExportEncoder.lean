namespace GoLean.Encoding.Json

/-- The owner identifies the embedded encoder state in the heap.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/export.go#L54-L55 -/
def exportEncoder (owner : Option Nat) : Except Unit Nat :=
  match owner with
  | none => .error ()
  | some id => .ok id

theorem exportEncoder_sameState (a b : Nat) :
    exportEncoder (some a) = exportEncoder (some b) ↔ a = b := by
  simp [exportEncoder]

end GoLean.Encoding.Json
