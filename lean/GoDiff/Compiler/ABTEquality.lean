import GoLean.Compiler.ABTEquality
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.ABTEquality

private def readNodes : List Int → List NodeView
  | k :: value :: id :: rest => ⟨k, value, id.toNat⟩ :: readNodes rest
  | _ => []

private def transcript (comparison : Option Bool × List Call) : String :=
  let result := comparison.1.map toString |>.getD "panic"
  let calls := comparison.2.map fun (a, b) => s!"{a}:{b}"
  result ++ ":" ++ String.intercalate "," calls

def main : IO Unit := runTuple fun row => do
  let same :: shared :: mode :: leftCount :: raw := row |
    throw (IO.userError "expected tree comparison metadata")
  let left := readNodes (raw.take (3 * leftCount.toNat))
  let right := readNodes (raw.drop (3 * leftCount.toNat))
  let compare : Comparator := fun a b =>
    match mode with
    | 0 => some (a == b)
    | 1 => some (a % 2 == b % 2)
    | 2 => some (a < b)
    | _ => none
  return String.intercalate "|" [
    toString (treeEquals (same != 0) (shared != 0) left right),
    transcript (treeEquiv (same != 0) (shared != 0) compare left right),
    toString (nodeEquals (shared != 0) left right),
    transcript (nodeEquiv (shared != 0) compare left right), treeString left]
