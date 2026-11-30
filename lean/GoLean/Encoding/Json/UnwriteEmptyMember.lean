import GoLean.Encoding.Json.Wire.Diagnostics
import GoLean.Encoding.Json.Wire.Lexical
import GoLean.Encoding.Json.StateEntryFlags

namespace GoLean.Encoding.Json

open StateEntryFlags

structure EmptyMemberResult where
  removed : Bool
  buffer : List Nat
  last : BitVec 64
  removeNamespaceEntry : Bool
  restoreName : Bool

private def emptyValueSize (buffer : List Nat) : Nat :=
  match buffer.reverse with
  | 108 :: 108 :: _ :: _ => 4
  | 34 :: 34 :: b :: _ => if b == 92 then 0 else 2
  | 125 :: 123 :: _ :: _ | 93 :: 91 :: _ :: _ => 2
  | _ => 0

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L251-L307
def unwriteEmptyObjectMember (last : BitVec 64) (buffer : List Nat)
    (allowDuplicate previousName : Bool) : Except String EmptyMemberResult :=
  if !isObject last || !needObjectName last || entryLength last == 0 then
    .error "BUG: must be called on an object after writing a value"
  else
    let n := emptyValueSize buffer
    if n == 0 then .ok ⟨false, buffer, last, false, false⟩
    else
      let b := Wire.trimSuffixWhitespace (buffer.take (buffer.length - n))
      let b := Wire.trimSuffixString (Wire.trimSuffixByte b 58)
      let b := Wire.trimSuffixByte (Wire.trimSuffixWhitespace b) 44
      let last := decrement (decrement last)
      .ok ⟨true, b, last, !allowDuplicate && isActiveNamespace last, previousName⟩

theorem unwriteEmptyObjectMember_keepsNonempty (last : BitVec 64) (buffer : List Nat)
    (dup prev : Bool) (obj : isObject last = true) (name : needObjectName last = true)
    (len : entryLength last ≠ 0) (h : emptyValueSize buffer = 0) :
    unwriteEmptyObjectMember last buffer dup prev = .ok ⟨false, buffer, last, false, false⟩ := by
  simp [unwriteEmptyObjectMember, obj, name, len, h]

end GoLean.Encoding.Json
