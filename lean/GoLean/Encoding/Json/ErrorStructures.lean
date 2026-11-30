namespace GoLean.Encoding.Json.ErrorStructures

structure Position where
  offset : Int
  pointer : List Nat

private def signedOffset (n : Int) : Int :=
  ((n + 9223372036854775808) % 18446744073709551616) - 9223372036854775808

/-- A successful collapse mutates both positions to the same combined position. -/
def collapseSemanticErrors (outer inner : Position) (direct : Bool) : Position × Position :=
  if direct then
    let merged := ⟨signedOffset (outer.offset + inner.offset), outer.pointer ++ inner.pointer⟩
    (merged, merged)
  else (outer, inner)

def unwrapSemanticError (receiver : Bool) (underlying : Nat) : Option Nat :=
  if receiver then some underlying else none

private def escapeToken : List Nat → List Nat
  | [] => []
  | 47 :: tail => 126 :: 49 :: escapeToken tail
  | 126 :: tail => 126 :: 48 :: escapeToken tail
  | byte :: tail => byte :: escapeToken tail

def newDuplicateNameError (position : Position) (name : Option (List Nat)) : Position :=
  match name with
  | none => position
  | some token => { position with pointer := position.pointer ++ 47 :: escapeToken token }

theorem collapseSemanticErrors_nondirect (outer inner : Position) :
    collapseSemanticErrors outer inner false = (outer, inner) := rfl

theorem unwrapSemanticError_nilReceiver (underlying : Nat) :
    unwrapSemanticError false underlying = none := rfl

theorem newDuplicateNameError_escaping :
    (newDuplicateNameError ⟨3, [47, 97]⟩ (some [126, 47])).pointer =
      [47, 97, 47, 126, 48, 126, 49] := rfl

end GoLean.Encoding.Json.ErrorStructures
