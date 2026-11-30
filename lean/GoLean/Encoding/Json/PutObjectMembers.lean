namespace GoLean.Encoding.Json

/-- The result records the pool insertion and the number of leading cells cleared.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/value.go#L291-L296 -/
def putObjectMembers (capacity length : Nat) : Bool × Nat :=
  if capacity < 1024 then (true, length) else (false, 0)

theorem putObjectMembers_belowCutoff (capacity length : Nat) (h : capacity < 1024) :
    putObjectMembers capacity length = (true, length) := by
  simp [putObjectMembers, h]

theorem putObjectMembers_atCutoff (length : Nat) :
    putObjectMembers 1024 length = (false, 0) := rfl

end GoLean.Encoding.Json
