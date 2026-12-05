import GoDiff.Math.Bits.Tuple
import GoLean.Unique.Handles

open GoLean.Unique

private def nan (bits : Nat) : Bool :=
  (bits >>> 52) % 2048 == 2047 && bits % 2^52 != 0

def main : IO Unit := runTuple fun row => do
  let [mode,x,y] := row.map Int.toNat | throw (IO.userError "expected unique handle case")
  let canonical := fun word : Nat => if mode == 0 then word % 256 else if mode == 3 then 0 else word
  let equal := fun a b : Nat =>
    if mode == 1 then !nan a && !nan b && (a == b || (a % 2^63 == 0 && b % 2^63 == 0))
    else a == b
  let (a,t) := make equal #[] (canonical x)
  let (b,t) := make equal t (canonical y)
  let (again,t) := make equal t (canonical x)
  let vals := [a,b,again].map fun h => (value t (some h)).getD 0
  return s!"{a == b}|{a == again}|{String.intercalate "," (vals.map toString)}|{(value t none).isNone}"
