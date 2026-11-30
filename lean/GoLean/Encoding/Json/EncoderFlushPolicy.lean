import GoLean.Encoding.Json.StateEntryFlags

namespace GoLean.Encoding.Json

open StateEntryFlags

-- Models capacities for which three times the capacity fits in Go int.
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L146-L155
def encoderNeedFlush (writer : Bool) (depth size capacity : Nat) : Bool :=
  writer && (depth == 1 || decide (size > 3 * capacity / 4))

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L231-L249
def encoderAvoidFlush (last : BitVec 64) (buffer : List Nat) : Bool :=
  if entryLength last == 0 || needObjectValue last then true
  else if needObjectName last && buffer.length ≥ 2 then
    [[108,108], [34,34], [123,125], [91,93]].contains (buffer.drop (buffer.length - 2))
  else false

theorem encoderNeedFlush_atThreshold (depth capacity : Nat) (h : depth ≠ 1) :
    encoderNeedFlush true depth (3 * capacity / 4) capacity = false := by
  simp [encoderNeedFlush, h]

theorem encoderAvoidFlush_emptyContainer (last : BitVec 64) (buffer : List Nat)
    (h : entryLength last = 0) : encoderAvoidFlush last buffer = true := by
  simp [encoderAvoidFlush, h]

end GoLean.Encoding.Json
