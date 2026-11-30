import GoLean.Regexp.Syntax.ClassExpansion
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax
open GoLean.Regexp.Syntax.ClassExpansion

private def pairs : List Nat → List RuneRange
  | lo :: hi :: rest => (lo, hi) :: pairs rest
  | _ => []

private def rows : List Nat → List Row
  | lo :: hi :: stride :: rest => ⟨lo, hi, stride⟩ :: rows rest
  | _ => []

private def showPairs (input : List RuneRange) : String :=
  String.intercalate "," (input.flatMap fun (lo, hi) => [toString lo, toString hi])

def main : IO Unit := runTuple fun row => do
  let cap :: size :: classSize :: point :: fold :: raw := row.map Int.toNat
    | throw (IO.userError "expected class expansion row")
  let store : ClassStore := ⟨pairs (raw.take (2 * size)), pairs (raw.take (2 * cap)), true⟩
  let tail := raw.drop (2 * cap)
  let input := pairs (tail.take (2 * classSize))
  let table := rows (tail.drop (2 * classSize))
  let (clean, storage) := cleanClass input
  let literal := appendLiteral store point (fold == 1)
  let foldedRange := appendFoldedRange store (input.head?.getD (point, point))
  let folded := appendFoldedClass store input
  let added := appendTable store table
  let negated := appendNegatedTable store table
  let showStore (s : ClassStore) := s!"{showPairs s.visible}/{showPairs s.backing}/{if s.shared then 1 else 0}"
  return String.intercalate "|" ([showPairs clean, showPairs storage] ++
    [literal, foldedRange, folded, added, negated].map showStore)
