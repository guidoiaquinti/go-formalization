import GoLean.Time.BinaryFormat
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def bytes (s : List Nat) := String.intercalate "," (s.map toString)

private def encWire : Except String (List Nat) → String
  | .ok raw => bytes raw
  | .error err => err

private def decWire : Except String (LocatedTime × Int) → String
  | .ok (t,o) => s!"{t.words.wall.toNat},{t.words.ext.toNat},{t.loc},{o}"
  | .error err => err

def main : IO Unit := runTuple fun row => do
  let wall :: ext :: utc :: offset :: localOffset :: size :: capacity :: raw := row |
    throw (IO.userError "expected binary format fields")
  let clock : ClockWords := ⟨← wordInput 64 wall, ← wordInput 64 ext⟩
  let raw := raw.map Int.toNat
  let back := raw.take capacity.toNat
  let b : BinaryBuffer := ⟨back.take size.toNat,back,true⟩
  let data := raw.drop capacity.toNat
  let (output, err) := timeAppendBinary clock (utc != 0) offset b
  let app := s!"{bytes output.visible}:{bytes output.old}:{output.shared}:{err.getD ""}"
  return String.intercalate "|" [app, encWire (timeMarshalBinary clock (utc != 0) offset),
    encWire (timeGobEncode clock (utc != 0) offset), decWire (timeUnmarshalBinary data localOffset),
    decWire (timeGobDecode data localOffset)]
