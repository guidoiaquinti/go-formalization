import GoLean.Compiler.ABTObservations
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.ABTObservations

private def entries : List Int → TreeView
  | key :: data :: tail => (key, data.toNat) :: entries tail
  | _ => []

private def wire : Option (Int × Nat) → String
  | none => "-2147483648:0"
  | some (key, value) => s!"{key}:{value}"

def main : IO Unit := runTuple fun row => do
  let key :: raw := row | throw (IO.userError "expected signed key and normalized entries")
  let t := entries raw
  let visit := String.intercalate "," ((treeVisit t).map (fun entry => wire (some entry)))
  return String.intercalate "|" [toString (treeEmpty t), toString (treeSingle t),
    toString (treeSize t), visit, toString (treeFind t key), wire (treeMin t),
    wire (treeMax t), wire (treeGlb t key), wire (treeGlbEq t key), wire (treeLub t key),
    wire (treeLubEq t key)]
