import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.InvalidFormatError

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let mode :: bytes := row | throw (IO.userError "expected coder mode")
  let coder :=
    if mode == 0 then InvalidFormatCoder.encoder
    else InvalidFormatCoder.decoder (mode != 1) 116
      (if mode == 3 then .error "syntax" else .ok 5)
  let (result, offset) := newInvalidFormatError coder (bytes.map Int.toNat)
    "bool" "" 0 (if mode == 0 then 0 else 1)
  return match result with
    | .error err => s!"{err} {offset}"
    | .ok e =>
      let cause := String.intercalate "," (e.cause.map toString)
      s!"{e.action} {e.goType} {e.kind} {e.offset} {offset}|{e.pointer}|{cause}"
