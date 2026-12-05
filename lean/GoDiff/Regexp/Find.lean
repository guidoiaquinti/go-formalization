import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.Find

open GoLean.Regexp.Find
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
  let start :: cond :: minimum :: longest :: count :: groups :: length :: rest := row
    | throw (IO.userError "expected regexp find fixture")
  let input := (rest.take length.toNat).map Int.toNat
  let code := (decode rest.length (rest.drop length.toNat)).toArray
  let p : Compiled := ⟨code, start.toNat, cond.toNat, minimum.toNat, longest = 1⟩
  let indexes := renderOption (renderList toString) (findIndex p input)
  let subIndexes := renderOption (renderList toString) (findSubmatchIndex p input count.toNat groups.toNat)
  let bytes := renderList (α := Nat) toString
  let sub := renderOption (renderList (renderOption bytes)) (findSubmatch p input count.toNat groups.toNat)
  let strSub := renderOption (renderList bytes) (findStringSubmatch p input count.toNat groups.toNat)
  return String.intercalate " " [renderOption bytes (findBytes p input), indexes, bytes (findString p input),
    indexes, sub, subIndexes, strSub, subIndexes]
