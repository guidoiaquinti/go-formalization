import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.ReplaceSplit

open GoLean.Regexp.ReplaceSplit
open GoLean.Regexp.Match (Compiled)
open GoLean.Regexp.Syntax.ProgramWalk (Inst)

private def decode : Nat → List Int → List Inst
  | fuel+1, op :: out :: arg :: runeCount :: rest =>
    let runes := (rest.take runeCount.toNat).toArray
    ⟨op.toNat, out.toNat, arg.toNat, runes⟩ :: decode fuel (rest.drop runeCount.toNat)
  | _, _ => []

private def readNames : Nat → List Int → List (List Nat) × List Int
  | fuel+1, len :: rest =>
    let (names, tail) := readNames fuel (rest.drop len.toNat)
    ((rest.take len.toNat).map Int.toNat :: names, tail)
  | _, tail => ([], tail)

private def renderList (render : α → String) (values : List α) : String :=
  "[" ++ String.intercalate "," (values.map render) ++ "]"

def main : IO Unit := runTuple fun row => do
  let start :: cond :: minimum :: longest :: count :: groups :: limit :: empty ::
      length :: templateLen :: rest := row
    | throw (IO.userError "expected regexp replacement fixture")
  let input := (rest.take length.toNat).map Int.toNat
  let rest := rest.drop length.toNat
  let template := (rest.take templateLen.toNat).map Int.toNat
  let (names, instructions) := readNames (groups.toNat+1) (rest.drop templateLen.toNat)
  let p : Compiled := ⟨(decode instructions.length instructions).toArray, start.toNat,
    cond.toNat, minimum.toNat, longest = 1⟩
  let bytes := renderList (α := Nat) toString
  let sliceBytes := fun xs : List Nat => if xs.isEmpty then "nil" else bytes xs
  let isName : Nat → Bool := fun r =>
    (65 ≤ r && r ≤ 90) || (97 ≤ r && r ≤ 122) || (48 ≤ r && r ≤ 57) || r = 233
  let repl := fun xs : List Nat => 35 :: xs ++ [36]
  let a := replaceTemplate p input template count.toNat groups.toNat names isName
  let b := replaceLiteral p input template count.toNat
  let c := replaceFunc p input count.toNat repl
  let direct := replaceAll p input (2*(groups.toNat+1)) count.toNat fun dst ids =>
    dst ++ [33, ids.length] ++ repl (GoLean.Regexp.FindAll.matchPair input ids)
  let parts := ((split p (empty = 1) input limit).map (renderList bytes)).getD "nil"
  return String.intercalate " " [sliceBytes a, bytes a, sliceBytes b, bytes b, sliceBytes c, bytes c,
    sliceBytes direct, parts]
