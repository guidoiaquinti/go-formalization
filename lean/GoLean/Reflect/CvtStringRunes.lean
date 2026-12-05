import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Reflect

open GoLean.Unicode.Utf8

structure StringRuneConversion where
  runes : List Nat
  target : Nat
  readOnly : Bool
  addressable : Bool
  nilSlice : Bool

private def scanStringRunes : List Nat → List Nat
  | [] => []
  | first :: rest =>
    let (rune, width) := decodeNonempty first rest
    rune :: scanStringRunes (rest.drop (width - 1))
termination_by bytes => bytes.length
decreasing_by simp [List.length_drop]; omega

/-- Go 1.27.0 reflect/value.go:3668–3670 and makeRunes. Go 1.27.0
runtime/string.go:237–258 ranges over the string in both passes. The
model constructs the same rune sequence and projects allocation to nilness. -/
def cvtStringRunes (bytes : List Nat) (target : Nat) (readOnly : Bool) : StringRuneConversion :=
  ⟨scanStringRunes bytes, target, readOnly, false, false⟩

/-- Each constructor consumes one decoder decision and emits its rune.
An invalid UTF-8 byte is a decoder decision of width one. -/
inductive StringRuneDecoding : List Nat → List Nat → Prop
  | empty : StringRuneDecoding [] []
  | step (first : Nat) (rest runes : List Nat) (rune width : Nat)
      (decoded : decodeRuneInString (first :: rest) = (rune, width))
      (following : StringRuneDecoding (rest.drop (width - 1)) runes) :
      StringRuneDecoding (first :: rest) (rune :: runes)

private theorem scanStringRunes_correct (bytes : List Nat) :
    StringRuneDecoding bytes (scanStringRunes bytes) := by
  cases bytes with
  | nil =>
    rw [scanStringRunes]
    exact .empty
  | cons first rest =>
    rw [scanStringRunes]
    generalize decoded : decodeNonempty first rest = pair
    rcases pair with ⟨rune, width⟩
    exact .step first rest _ rune width decoded
      (scanStringRunes_correct (rest.drop (width - 1)))
termination_by bytes.length
decreasing_by simp [List.length_drop]; omega

theorem cvtStringRunes_decoder (bytes : List Nat) (target : Nat) (readOnly : Bool) :
    let result := cvtStringRunes bytes target readOnly
    StringRuneDecoding bytes result.runes ∧ result.target = target ∧
      result.readOnly = readOnly ∧ result.addressable = false ∧ result.nilSlice = false := by
  simp [cvtStringRunes, scanStringRunes_correct]

theorem cvtStringRunes_empty (target : Nat) (readOnly : Bool) :
    cvtStringRunes [] target readOnly = ⟨[], target, readOnly, false, false⟩ := by
  simp [cvtStringRunes, scanStringRunes]

end GoLean.Reflect
