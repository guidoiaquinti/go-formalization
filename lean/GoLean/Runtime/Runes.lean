import GoLean.Unicode.Utf8.AppendRune
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Runtime.Runes

open GoLean.Unicode.Utf8

-- Go 1.27.0 src/runtime/utf8.go:43–133 and string.go:237–318.
private def rangedRunes : Nat → List Nat → List Nat
  | 0, _ => []
  | _ + 1, [] => []
  | fuel + 1, bytes@(_ :: _) =>
    let (value, width) := decodeRuneInString bytes
    value :: rangedRunes fuel (bytes.drop width)

def countrunes (bytes : List Nat) : Nat :=
  (rangedRunes bytes.length bytes).length

def decoderune (bytes : List Nat) (start : BitVec 64) : Nat × BitVec 64 :=
  match bytes.drop start.toNat with
  | [] => (65533, start + 1)
  | b :: rest =>
    if b < 128 then (65533, start + 1)
    else
      let (value, width) := decodeRuneInString (b :: rest)
      (value, start + BitVec.ofNat 64 width)

def encoderune (value : Int) : List Nat := appendRune [] value

def intstring (value : Int) : List Nat :=
  let narrowed := (BitVec.ofInt 32 value).toInt
  appendRune [] (if narrowed == value then value else 65533)

def stringtoslicerune (scratch : Bool) (bytes : List Nat) : List Nat × Bool :=
  let runes := rangedRunes bytes.length bytes
  (runes, scratch && runes.length ≤ 32)

def slicerunetostring (scratch : Bool) (runes : List Int) : List Nat × Bool :=
  let bytes := runes.flatMap (appendRune [])
  (bytes, scratch && bytes.length > 0 && bytes.length + 3 ≤ 32)

theorem countrunes_empty : countrunes [] = 0 := rfl

theorem decoderune_empty (start : BitVec 64) :
    decoderune [] start = (65533, start + 1) := by simp [decoderune]

theorem encoderune_ascii : encoderune 65 = [65] := rfl

theorem intstring_noNarrowing : intstring 4294967361 = [239, 191, 189] := rfl

theorem stringtoslicerune_emptyScratch : stringtoslicerune true [] = ([], true) := rfl

theorem slicerunetostring_empty (scratch : Bool) :
    slicerunetostring scratch [] = ([], false) := by cases scratch <;> decide

end GoLean.Runtime.Runes
