import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.FindIteration

open GoLean.Regexp.FindIteration
open GoLean.Regexp.Match (Compiled)
open GoLean.Regexp.Syntax.ProgramWalk (Inst)

private def decode : Nat → List Int → List Inst
  | fuel+1, op :: out :: arg :: runeCount :: rest =>
    let runes := (rest.take runeCount.toNat).toArray
    ⟨op.toNat, out.toNat, arg.toNat, runes⟩ :: decode fuel (rest.drop runeCount.toNat)
  | _, _ => []

private def renderList (render : α → String) (values : List α) : String :=
  "[" ++ String.intercalate "," (values.map render) ++ "]"

private def render (value : Option (List Int)) : String :=
  (value.map (renderList toString)).getD "nil"

def main : IO Unit := runTuple fun row => do
  let start :: cond :: minimum :: longest :: count :: groups :: pos :: directCount :: mode ::
      dst :: max :: receive :: length :: rest := row
    | throw (IO.userError "expected regexp iteration fixture")
  let input := (rest.take length.toNat).map Int.toNat
  let code := (decode rest.length (rest.drop length.toNat)).toArray
  let p : Compiled := ⟨code, start.toNat, cond.toNat, minimum.toNat, longest = 1⟩
  let direct := find p input (mode = 2) pos.toNat directCount.toNat (if dst = 1 then [99] else [])
  let found := collectMatches p input count.toNat groups.toNat max receive.toNat
  return String.intercalate " " [render (findReaderIndex p input),
    render (findReaderSubmatchIndex p input count.toNat groups.toNat), render direct,
    renderList (renderList toString) found]
