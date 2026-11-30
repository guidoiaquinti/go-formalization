import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ErrorStructures

open GoLean.Encoding.Json.ErrorStructures

private def octets (xs : List Nat) := String.intercalate "," (xs.map toString)

private def render (p : Position) := s!"{p.offset}:{octets p.pointer}"

def main : IO Unit := runTuple fun row => do
  let [outer, inner, name] := (row.drop 6).splitOn (-2) |
    throw (IO.userError "expected error pointers and decoded name")
  let [mode, a, b, hasName, underlying] := row.take 5 |
    throw (IO.userError "expected error structure header")
  let aPos : Position := ⟨a, outer.map Int.toNat⟩
  let bPos : Position := ⟨b, inner.map Int.toNat⟩
  let (finalA, finalB) := collapseSemanticErrors aPos bPos (mode == 0)
  let unwrap := unwrapSemanticError (mode != 3) underlying.toNat
  let duplicate := newDuplicateNameError aPos (if hasName != 0 then some (name.map Int.toNat) else none)
  return String.intercalate "|" [
    render finalA, render finalB, unwrap.map toString |>.getD "nil pointer", render duplicate]
