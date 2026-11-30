import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.EncoderFlushPolicy

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, writer, depth, size, capacity] =>
    return toString (encoderNeedFlush (writer != 0) depth.toNat size.toNat capacity.toNat)
  | 1 :: entry :: bytes =>
    let last ← wordInput 64 entry
    return toString (encoderAvoidFlush last (bytes.map Int.toNat))
  | _ => throw (IO.userError "invalid flush policy row")
