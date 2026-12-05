import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerRecordBuiltin

open GoLean.Go.Types.CheckerRecordBuiltin

private def syntaxTree : List Int → Option Expression
  | [0, node] => some (.identifier node.toNat)
  | [1, node, lhs, sel] => some (.qualified node.toNat lhs.toNat sel.toNat)
  | 2 :: node :: rest => (syntaxTree rest).map (.parenthesized node.toNat)
  | _ => none

private def entries : List Int → Option (List (Nat × TypeAndValue))
  | [] => some []
  | id :: mode :: ty :: value :: rest => do
    let tail ← entries rest
    return (id.toNat, ⟨mode.toNat, ty.toNat, value.toNat⟩) :: tail
  | _ => none

private def snapshot (table : Records) : String :=
  match table with
  | none => "-"
  | some vals => String.intercalate "," <| ((vals.map Prod.fst).mergeSort).filterMap fun id =>
    (vals.lookup id).map fun entry => s!"{id}:{entry.mode}:{entry.type}:{entry.value}"

def main : IO Unit := runTuple fun row => do
  let enabled :: n :: first :: second :: rest := row | throw (IO.userError "incomplete builtin recording profile")
  let some e := syntaxTree (rest.take n.toNat) | throw (IO.userError "invalid builtin expression")
  let some prior := entries (rest.drop n.toNat) | throw (IO.userError "invalid prior records")
  let input := if enabled == 1 then some prior else none
  let initial := checkerRecordBuiltinType input first.toNat e
  let final := checkerRecordBuiltinType initial second.toNat e
  return snapshot initial ++ ";" ++ snapshot final
