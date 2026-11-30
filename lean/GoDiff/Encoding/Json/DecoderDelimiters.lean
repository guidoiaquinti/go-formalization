import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderDelimiters

open GoLean.Encoding.Json.DecoderDelimiters
open GoLean.Encoding.Json.TokenStack

def main : IO Unit := runTuple fun row => do
  let [phase, delim, next, offset, spaces] := row | throw (IO.userError "missing delimiter metadata")
  let last := #[0, 1, 0, 1, 0x8000000000000000, 0x8000000000000001,
    0x8000000000000002][phase.toNat]!
  let m : Machine := { stack := if phase < 2 then [] else [0], last := BitVec.ofNat 64 last }
  let unread := (List.replicate spaces.toNat 32) ++ [120]
  let report := fun d : Diagnostic => s!"{d.offset} {d.location}"
  let direct := (checkDelim m delim.toNat (BitVec.ofInt 8 next) offset.toNat unread).map report
  let ioResult := match checkDelimBeforeIOError m delim.toNat offset.toNat unread () with
    | .inl _ => "reader"
    | .inr diagnostic => report diagnostic
  return direct.getD "ok" ++ "|" ++ ioResult
