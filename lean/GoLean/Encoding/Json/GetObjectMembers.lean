namespace GoLean.Encoding.Json

/-- The outer option is a pool hit. The inner option is a nonnil slice
with its current length and capacity.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/value.go#L284-L290 -/
def getObjectMembers (selected : Option (Option (Nat × Nat))) : Bool × Option (Nat × Nat) :=
  (selected.isSome, selected.join.map fun (_, capacity) => (0, capacity))

theorem getObjectMembers_reslices (length capacity : Nat) :
    getObjectMembers (some (some (length, capacity))) = (true, some (0, capacity)) := rfl

theorem getObjectMembers_miss :
    getObjectMembers none = (false, none) := rfl

end GoLean.Encoding.Json
