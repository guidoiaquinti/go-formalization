import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.AllIterators

open GoLean.Regexp.AllIterators
open GoLean.Regexp.Match (Compiled)
open GoLean.Regexp.Syntax.ProgramWalk (Inst)

private def decode : Nat → List Int → List Inst
  | fuel+1, op :: out :: arg :: runeCount :: rest =>
    let runes := (rest.take runeCount.toNat).toArray
    ⟨op.toNat, out.toNat, arg.toNat, runes⟩ :: decode fuel (rest.drop runeCount.toNat)
  | _, _ => []

private def renderList (render : α → String) (values : List α) : String :=
  "[" ++ String.intercalate "," (values.map render) ++ "]"

private def renderOption (render : α → String) (value : Option α) : String :=
  (value.map render).getD "nil"

def main : IO Unit := runTuple fun row => do
  let start :: cond :: minimum :: longest :: count :: groups :: limit :: receive :: length :: rest := row
    | throw (IO.userError "expected regexp all iterators fixture")
  let input := (rest.take length.toNat).map Int.toNat
  let code := (decode rest.length (rest.drop length.toNat)).toArray
  let p : Compiled := ⟨code, start.toNat, cond.toNat, minimum.toNat, longest = 1⟩
  let bytes := renderList (α := Nat) toString
  let indices := renderList (renderList toString)
  let a := renderList bytes (allText p input limit receive.toNat)
  let ai := indices (allIndex p input limit receive.toNat)
  let c := renderList (renderList (renderOption bytes))
    (allSubmatch p input count.toNat groups.toNat limit receive.toNat)
  let d := renderList (renderList bytes)
    (allStringSubmatch p input count.toNat groups.toNat limit receive.toNat)
  let ci := indices (allSubmatchIndex p input count.toNat groups.toNat limit receive.toNat)
  return String.intercalate " " [a, ai, a, ai, c, ci, d, ci]
