import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.Match

open GoLean.Regexp.Match
open GoLean.Regexp.Syntax.ProgramWalk (Inst)

private def decode : Nat → List Int → List Inst
  | fuel+1, op :: out :: arg :: runeCount :: rest =>
    let runes := (rest.take runeCount.toNat).toArray
    ⟨op.toNat, out.toNat, arg.toNat, runes⟩ :: decode fuel (rest.drop runeCount.toNat)
  | _, _ => []

def main : IO Unit := runTuple fun row => do
  let failure :: start :: cond :: minimum :: longest :: length :: rest := row
    | throw (IO.userError "expected regexp match fixture")
  let input := (rest.take length.toNat).map Int.toNat
  let code := (decode rest.length (rest.drop length.toNat)).toArray
  let p : Compiled := ⟨code, start.toNat, cond.toNat, minimum.toNat, longest = 1⟩
  let render (b : Bool) : String := if b then "1" else "0"
  let pkg := packageMatch (if failure = 0 then .ok {p with longest := false} else .error failure.toNat) input
  let method := if failure = 0 then render (methodMatch p input) else "-"
  let packageResult := render pkg.1 ++ ":" ++ toString (pkg.2.getD 0)
  return String.intercalate " " [packageResult, packageResult, packageResult, method, method, method]
