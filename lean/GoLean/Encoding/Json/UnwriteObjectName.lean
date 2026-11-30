import GoLean.Encoding.Json.Wire.StringRead
import GoLean.Encoding.Json.Wire.Lexical
import GoLean.Encoding.Json.StateEntryFlags

namespace GoLean.Encoding.Json

open StateEntryFlags

structure UnwrittenName where
  name : List Nat
  buffer : List Nat
  last : BitVec 64
  removeNamespaceEntry : Bool

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L310-L334
-- A successful call also clears the last object-name slot.
def unwriteOnlyObjectMemberName (last : BitVec 64) (buffer : List Nat)
    (allowDuplicate : Bool) : Except String UnwrittenName :=
  if !isObject last || entryLength last != 1 then
    .error "BUG: must be called on an object after writing first name"
  else
    let before := Wire.trimSuffixString buffer
    let quoted := buffer.drop before.length
    let name := (Wire.StringRead.unquoteMayCopy quoted (!quoted.contains 92)).1
    let last := decrement last
    .ok ⟨name, Wire.trimSuffixWhitespace before, last, !allowDuplicate && isActiveNamespace last⟩

theorem unwriteOnlyObjectMemberName_rejectsArray (last : BitVec 64)
    (buffer : List Nat) (allowDuplicate : Bool) (h : isObject last = false) :
    unwriteOnlyObjectMemberName last buffer allowDuplicate =
      .error "BUG: must be called on an object after writing first name" := by
  simp [unwriteOnlyObjectMemberName, h]

end GoLean.Encoding.Json
