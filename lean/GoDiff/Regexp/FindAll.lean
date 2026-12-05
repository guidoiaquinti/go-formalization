import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.FindAll

open GoLean.Regexp.FindAll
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
  let start :: cond :: minimum :: longest :: count :: groups :: limit :: length :: rest := row
    | throw (IO.userError "expected regexp FindAll fixture")
  let input := (rest.take length.toNat).map Int.toNat
  let code := (decode rest.length (rest.drop length.toNat)).toArray
  let p : Compiled := ⟨code, start.toNat, cond.toNat, minimum.toNat, longest = 1⟩
  let bytes := renderList (α := Nat) toString
  let indices := renderOption (renderList (renderList toString))
  let a := renderOption (renderList bytes) (findAll p input limit)
  let ai := indices (findAllIndex p input limit)
  let c := renderOption (renderList (renderList (renderOption bytes)))
    (findAllSubmatch p input count.toNat groups.toNat limit)
  let d := renderOption (renderList (renderList bytes))
    (findAllStringSubmatch p input count.toNat groups.toNat limit)
  let ci := indices (findAllSubmatchIndex p input count.toNat groups.toNat limit)
  return String.intercalate " " [a, ai, a, ai, c, ci, d, ci]
