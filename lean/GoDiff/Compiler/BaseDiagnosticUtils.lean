import GoLean.Compiler.BaseDiagnosticUtils
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.BaseDiagnosticUtils
open GoLean.Compiler.LogoptMetadata (normalizedPosition)

private def wire (xs : List Nat) := String.intercalate "," (xs.map toString)

def main : IO Unit := runTuple fun row => do
  let a :: al :: ac :: b :: bl :: bc :: n :: i :: j :: count :: raw := row |
    throw (IO.userError "expected diagnostic metadata and timing labels")
  let bytes := raw.map Int.toNat
  let left := bytes.take count.toNat
  let right := bytes.drop count.toNat
  let p := normalizedPosition a.toNat al.toNat ac.toNat
  let q := normalizedPosition b.toNat bl.toNat bc.toNat
  let positionAt := fun index : Int => if index.toNat % 2 == 0 then p else q
  let ids := List.range n.toNat
  let less := if n == 0 then "-" else toString (byPosLess (positionAt i) (positionAt j))
  return s!"{wire (commonPrefix left right)}|{isNumber left}|{sameLine a.toNat b.toNat p q}|{byPosLen ids}|{less}|{wire (byPosSwap ids i.toNat j.toNat)}"
