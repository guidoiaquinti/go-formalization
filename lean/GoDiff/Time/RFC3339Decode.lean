import GoLean.Time.RFC3339Decode
import GoDiff.Math.Bits.Tuple

open GoLean.Time

def main : IO Unit := runTuple fun row => do
  let width :: mode :: west :: east :: raw := row | throw (IO.userError "expected location profile and RFC3339 bytes")
  let lookup := fun sec => if mode < 2 then (0 : Int) else if sec < 0 then west else east
  return match parseRFC3339 width.toNat (raw.map Int.toNat) mode.toNat lookup with
  | none => "false:0,0,0,0"
  | some (t,offset) => s!"true:{t.words.wall.toNat},{t.words.ext.toNat},{t.loc},{offset}"
