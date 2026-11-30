import GoLean.Encoding.Json.Pointer
import GoLean.Encoding.Json.PointerSuffix
import GoLean.Encoding.Json.Wire.Diagnostics

namespace GoLean.Encoding.Json

inductive SyntaxCause where
  | eof | io | unexpectedEOF | other | invalidText (size : Nat) | mismatch

inductive SyntaxState where
  | encoder | root | array | object

structure SyntaxLocation where
  offset : Int
  pointer : List Nat
  context : Nat

/-- None denotes an unchanged I/O error; context identifies a rewritten mismatch.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/errors.go#L74-L118 -/
def wrapSyntacticError (state : SyntaxState) (cause : SyntaxCause) (suffix : Option (List Nat))
    (legacy : Bool) (offset : Int) (pointer unread : List Nat) : Option SyntaxLocation :=
  match cause, suffix with
  | .eof, none | .io, none => none
  | _, _ =>
    let ptr := suffix.elim pointer (appendPointerSuffix pointer)
    let (context, parent) := match cause with
      | .mismatch => match state with
        | .encoder => (0, false)
        | .root => (1, false)
        | .array => (2, true)
        | .object => (3, true)
      | _ => (0, false)
    let adjust := match cause with
      | .unexpectedEOF => 0
      | .invalidText n => n
      | .mismatch => if context == 0 then 1
        else (Wire.newInvalidCharacterError unread []).what.length
      | _ => 1
    some ⟨offset + (if legacy then Int.ofNat adjust else 0),
      if parent then Pointer.parent ptr else ptr, context⟩

theorem wrapSyntacticError_directIO (state : SyntaxState) (legacy : Bool)
    (offset : Int) (pointer unread : List Nat) :
    wrapSyntacticError state .eof none legacy offset pointer unread = none ∧
    wrapSyntacticError state .io none legacy offset pointer unread = none :=
  ⟨rfl, rfl⟩

theorem wrapSyntacticError_legacyText (state : SyntaxState) (size : Nat)
    (offset : Int) (pointer unread : List Nat) :
    wrapSyntacticError state (.invalidText size) none true offset pointer unread =
      some ⟨offset + Int.ofNat size, pointer, 0⟩ := rfl

end GoLean.Encoding.Json
