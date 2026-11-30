import GoLean.Encoding.Json.ReformatValue
import GoLean.Encoding.Json.EncoderDelimWhitespace

namespace GoLean.Encoding.Json

structure ArrayReformatResult where
  output : List Nat
  consumed : Nat
  issue : Nat
  index : Option Nat := none

/-- Formats an array and attaches the index at which an element formatter fails.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L827-L892 -/
def reformatArray (multiline commaSpace : Bool) (leading indent dst src : List Nat)
    (depth : Nat) (element : ReformatContainer) : ArrayReformatResult :=
  if src.head? != some 91 then ⟨dst, 0, 4, none⟩
  else if depth == 10001 then ⟨dst, 0, 3, none⟩
  else
    let out := dst ++ [91]
    let pos := skipSpace 1
    if pos ≥ src.length then ⟨out, pos, 1, none⟩
    else if src[pos]? == some 93 then ⟨out ++ [93], pos + 1, 0, none⟩
    else loop src.length out pos 0
where
  skipSpace (pos : Nat) := pos + Wire.consumeWhitespace (src.drop pos)
  indentAt (out : List Nat) (n : Nat) :=
    if multiline then appendEncoderIndent out leading indent (Int.ofNat n) else out
  loop : Nat → List Nat → Nat → Nat → ArrayReformatResult
    | 0, out, pos, _ => ⟨out, pos, 1, none⟩
    | fuel + 1, out, pos, index =>
      let out := indentAt out (depth + 1)
      let pos := skipSpace pos
      if pos ≥ src.length then ⟨out, pos, 1, none⟩
      else
        let (out, consumed, issue) := element out (src.drop pos) (depth + 1)
        if issue != 0 then ⟨out, pos + consumed, issue, some index⟩
        else
          let pos := skipSpace (pos + consumed)
          match src[pos]? with
          | none => ⟨out, pos, 1, none⟩
          | some 44 => loop fuel (out ++ (if commaSpace then [44,32] else [44])) (pos + 1) (index + 1)
          | some 93 => ⟨indentAt out depth ++ [93], pos + 1, 0, none⟩
          | _ => ⟨out, pos, 2, none⟩

theorem reformatArray_empty (multi comma : Bool) (leading indent dst tail : List Nat)
    (depth : Nat) (element : ReformatContainer) (h : depth ≠ 10001) :
    reformatArray multi comma leading indent dst (91 :: 93 :: tail) depth element =
      ⟨dst ++ [91, 93], 2, 0, none⟩ := by
  have hs : reformatArray.skipSpace (91 :: 93 :: tail) 1 = 1 := rfl
  simp [reformatArray, h, hs, List.append_assoc]


end GoLean.Encoding.Json
