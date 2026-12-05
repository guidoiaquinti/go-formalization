import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerRecording

open GoLean.Go.Types.CheckerRecording

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, enabled, _, obj] => pure (checkerRecordDef (enabled == 1) obj.toNat)
  | [1, enabled, _, obj] => pure (checkerRecordUse (enabled == 1) obj.toNat)
  | [2, enabled, prior, variant] =>
    pure (checkerRecordTypeAndValue (enabled == 1) (prior == 1) variant.toNat)
  | [3, lhs, prior, form] => pure (checkerUse1 (lhs == 1) (prior == 1) form.toNat)
  | _ => throw (IO.userError "incomplete checker recording profile")
