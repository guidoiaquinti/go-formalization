import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.SpecNames

open GoLean.Go.Doc

private def specs : List Int → List (Option Nat) → List (NameSpec Nat)
  | [], _ => []
  | -2 :: rest, names => .value names.reverse :: specs rest []
  | -3 :: rest, _ => .invalid :: specs rest []
  | name :: rest, names =>
    specs rest ((if name < 0 then none else some name.toNat) :: names)

def main : IO Unit := runTuple fun row => do
  match specNames (specs (row.drop 1) []) with
  | .error () => return "panic"
  | .ok names => return "ok:" ++ String.intercalate "," (names.map toString)
