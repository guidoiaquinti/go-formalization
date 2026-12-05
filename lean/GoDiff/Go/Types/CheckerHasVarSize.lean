import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerHasVarSize

open GoLean.Go.Types.CheckerHasVarSize

private def fixture : Int → Shape
  | 1 => .parameter
  | 8 => .array .parameter
  | 9 => .array .fixed
  | 10 => .alias (.array .parameter)
  | 11 => .fields .fixed .parameter
  | _ => .fixed

private def fresh : Cache := fun _ => none

private def status (result : Bool × Cache) : String :=
  let cache := ([0, 1, 2] : List Nat).map fun i =>
    (result.2 i).elim "-" (fun value => if value then "1" else "0")
  toString result.1 ++ ":" ++ String.join cache

def main : IO Unit := runTuple fun row => do
  let [left, right, form, warm] := row | throw (IO.userError "expected size fixture")
  let left := Shape.named 1 (fixture left) false
  let right := Shape.named 2 (fixture right) false
  let rhs := match form with
    | 0 => Shape.fields left right
    | 1 => Shape.array (.fields left right)
    | 2 => Shape.fixed
    | 3 => Shape.alias left
    | _ => Shape.fields left right
  let root := Shape.named 0 rhs (form == 4)
  let before := match warm with
    | 0 => fresh
    | 1 => (hasVarSize left fresh).2
    | 2 => (hasVarSize right fresh).2
    | _ => (hasVarSize root fresh).2
  let first := hasVarSize root before
  return status first ++ ";" ++ status (hasVarSize root first.2)
