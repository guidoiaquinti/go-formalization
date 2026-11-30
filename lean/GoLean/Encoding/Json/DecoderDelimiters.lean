import GoLean.Encoding.Json.TokenStack
import GoLean.Encoding.Json.Wire.Lexical

namespace GoLean.Encoding.Json.DecoderDelimiters

open TokenStack

structure Diagnostic where
  offset : Nat
  location : String
  deriving DecidableEq

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L390-L407
def checkDelim (m : Machine) (delim : Nat) (next : BitVec 8)
    (offset : Nat) (unread : List Nat) : Option Diagnostic :=
  let expected := needDelim m next
  if expected == delim then none
  else
    let location :=
      if expected == 58 then "after object name (expecting ':')"
      else if expected == 44 then
        if StateEntryFlags.isObject m.last then "after object value (expecting ',' or '}')"
        else "after array element (expecting ',' or ']')"
      else "at start of value"
    some ⟨offset + Wire.consumeWhitespace unread, location⟩

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L368-L380
def checkDelimBeforeIOError (m : Machine) (delim offset : Nat) (unread : List Nat)
    (error : α) : α ⊕ Diagnostic :=
  match checkDelim m delim (BitVec.ofNat 8 34) offset unread with
  | none => .inl error
  | some diagnostic => .inr diagnostic

theorem checkDelim_matches (m : Machine) (next : BitVec 8) (offset : Nat) (unread : List Nat) :
    checkDelim m (needDelim m next) next offset unread = none := by
  simp [checkDelim]

theorem checkDelimBeforeIOError_preserves (m : Machine) (offset : Nat) (unread : List Nat)
    (error : α) :
    checkDelimBeforeIOError m (needDelim m (BitVec.ofNat 8 34)) offset unread error =
      .inl error := by
  simp [checkDelimBeforeIOError, checkDelim_matches]

end GoLean.Encoding.Json.DecoderDelimiters
