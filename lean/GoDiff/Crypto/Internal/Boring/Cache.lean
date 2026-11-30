import GoLean.Crypto.Internal.Boring.Cache
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.Boring.Cache

private def apply (cache : Cache) (op key value : Nat) : Cache × Nat :=
  match op with
  | 0 => (clear cache, 0)
  | 1 => get cache key
  | 2 => (put cache key value, 0)
  | 3 => (table cache, 0)
  | 4 => (register cache, 0)
  | 5 => (registerCache cache, 0)
  | _ => (collect cache, 0)

private def run (cache : Cache) : List Nat → List String
  | op :: key :: value :: rest =>
    let (after, found) := apply cache op key value
    s!"{after.tableID},{after.entries.length},{found}" :: run after rest
  | _ => []

def main : IO Unit := runTuple fun row =>
  pure (String.intercalate "|" (run {} (row.map Int.toNat)))
