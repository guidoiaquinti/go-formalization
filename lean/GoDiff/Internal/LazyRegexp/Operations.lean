import GoDiff.Math.Bits.Tuple
import GoLean.Internal.LazyRegexp.Names
import GoLean.Regexp.Find
import GoLean.Regexp.ReplaceSplit

open GoLean.Regexp.Match (Compiled methodMatch)
open GoLean.Regexp.Syntax.ProgramWalk (Inst)
open GoLean.Regexp.Find
open GoLean.Regexp.FindAll (findAll)
open GoLean.Regexp.ReplaceSplit (replaceTemplate)

private def decode : Nat → List Int → List Inst
  | fuel + 1, op :: out :: arg :: runeCount :: rest =>
    let runes := (rest.take runeCount.toNat).toArray
    ⟨op.toNat, out.toNat, arg.toNat, runes⟩ :: decode fuel (rest.drop runeCount.toNat)
  | _, _ => []

private def readNames : Nat → List Int → List (List Nat) × List Int
  | fuel + 1, len :: rest =>
    let (names, tail) := readNames fuel (rest.drop len.toNat)
    ((rest.take len.toNat).map Int.toNat :: names, tail)
  | _, tail => ([], tail)

private def list (render : α → String) (values : List α) : String :=
  "[" ++ String.intercalate "," (values.map render) ++ "]"

private def renderOption (render : α → String) (value : Option α) : String :=
  value.elim "nil" render

def main : IO Unit := runTuple fun row => do
  let start :: cond :: count :: groups :: limit :: inputLength :: templateLength :: data := row
    | throw (IO.userError "expected regexp program and inputs")
  let input := (data.take inputLength.toNat).map Int.toNat
  let data := data.drop inputLength.toNat
  let template := (data.take templateLength.toNat).map Int.toNat
  let (names, instructions) := readNames (groups.toNat + 1) (data.drop templateLength.toNat)
  let program : Compiled := ⟨(decode instructions.length instructions).toArray,
    start.toNat, cond.toNat, 0, false⟩
  let bytes := list (α := Nat) toString
  let isName : Nat → Bool := fun r =>
    (65 ≤ r && r ≤ 90) || (97 ≤ r && r ≤ 122) || (48 ≤ r && r ≤ 57) || r = 233
  let replacement := replaceTemplate program input template count.toNat groups.toNat names isName
  return String.intercalate " " [bytes (findString program input),
    renderOption (list bytes) (findAll program input limit),
    renderOption (list bytes) (findStringSubmatch program input count.toNat groups.toNat),
    renderOption (list toString) (findSubmatchIndex program input count.toNat groups.toNat),
    renderOption (list (renderOption bytes)) (findSubmatch program input count.toNat groups.toNat),
    toString (methodMatch program input), if replacement.isEmpty then "nil" else bytes replacement,
    bytes replacement, list bytes (GoLean.Internal.LazyRegexp.subexpNames names)]
