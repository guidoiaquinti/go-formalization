import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.AppendFormat

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let mode :: failed :: size :: tail := row | throw (IO.userError "expected append inputs")
  let dst := (tail.take size.toNat).map Int.toNat
  let src := (tail.drop size.toNat).map Int.toNat
  let opts := if mode == 0 then [] else [ComposeOptions.Source.bools 2049]
  let (out, err) := appendFormat dst src opts fun opts _ =>
    if failed != 0 then .error "write error"
    else if !flagsGet opts.flags 16 then .error "newline enabled"
    else if flagsGet opts.flags 2048 then .ok [10, 9, 49] else .ok [49]
  return s!"{err.getD "ok"}|" ++ String.intercalate "," (out.map toString)
