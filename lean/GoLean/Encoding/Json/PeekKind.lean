import GoLean.Encoding.Json.TokenStack
import GoLean.Encoding.Json.ValueTokens

namespace GoLean.Encoding.Json

structure PeekResult where
  kind : Nat
  position : Int
  issue : Nat

/-- Buffered-reader projection. Issue codes distinguish success, EOF,
unexpected EOF, and a delimiter error.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L317-L366 -/
def peekBufferedKind (tokens : TokenStack.Machine) (buffer : List Nat)
    (previous : Nat) (cached : Int) : PeekResult :=
  let kindAt := fun pos => ValueTokens.normalize (buffer[pos]?.getD 0)
  if cached > 0 then ⟨kindAt cached.toNat, cached, 0⟩
  else
    let start := previous + Wire.consumeWhitespace (buffer.drop previous)
    if start == buffer.length then
      ⟨0, -1, if tokens.stack.isEmpty then 1 else 2⟩
    else
      let b := buffer[start]?.getD 0
      let delim := if b == 44 || b == 58 then b else 0
      let pos := if delim == 0 then start
        else start + 1 + Wire.consumeWhitespace (buffer.drop (start + 1))
      if pos == buffer.length then
        ⟨0, -1, if TokenStack.needDelim tokens 34 == delim then 2 else 3⟩
      else
        let kind := kindAt pos
        if TokenStack.needDelim tokens (BitVec.ofNat 8 kind) == delim then
          ⟨kind, Int.ofNat pos, 0⟩
        else ⟨0, -1, 3⟩

theorem peekBufferedKind_usesPositiveCache (tokens : TokenStack.Machine)
    (buffer : List Nat) (previous : Nat) (cached : Int) (h : 0 < cached) :
    peekBufferedKind tokens buffer previous cached =
      ⟨ValueTokens.normalize (buffer[cached.toNat]?.getD 0), cached, 0⟩ := by
  simp [peekBufferedKind, h]

/-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L314-L316 -/
def peekTextKind (tokens : TokenStack.Machine) (buffer : List Nat)
    (previous : Nat) (cached : Int) : PeekResult :=
  peekBufferedKind tokens buffer previous cached

theorem peekTextKind_forwards (tokens : TokenStack.Machine) (buffer : List Nat)
    (previous : Nat) (cached : Int) :
    peekTextKind tokens buffer previous cached =
      peekBufferedKind tokens buffer previous cached := rfl

end GoLean.Encoding.Json
