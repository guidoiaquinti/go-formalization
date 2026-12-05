import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerUpdateExprValue

open GoLean.Go.Types.CheckerUpdateExprValue

private def decode : List Int → Option (List (Nat × Entry Nat))
  | [] => some []
  | node :: lhs :: mode :: kind :: value :: rest => do
    let tail ← decode rest
    return (node.toNat, ⟨lhs == 1, mode.toNat, kind.toNat, value.toNat⟩) :: tail
  | _ => none

private def snapshot (cache : Cache Nat) : String :=
  match cache with
  | none => "-"
  | some entries =>
    String.intercalate "," <| (List.range 3).map fun key =>
      match entries.lookup key with
      | none => "_"
      | some e => s!"{e.isLeftShiftOperand}/{e.mode}/{e.basicType}/{e.value}"

def main : IO Unit := runTuple fun row => do
  let enabled :: target :: first :: second :: rest := row | throw (IO.userError "incomplete value update profile")
  let some entries := decode rest | throw (IO.userError "invalid expression cache entries")
  let cache := if enabled == 1 then some entries else none
  let step := checkerUpdateExprVal cache target.toNat first.toNat
  let final := checkerUpdateExprVal step target.toNat second.toNat
  return snapshot step ++ ";" ++ snapshot final
