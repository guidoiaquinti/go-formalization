import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.Inputs

open GoLean.Regexp.Inputs

private def render (s : State) : String :=
  s!"{s.bytes} {s.text} {s.reader} {s.position} {if s.atEnd then 1 else 0}"

def main : IO Unit := runTuple fun row => do
  let [oldBytes, oldString, oldReader, position, atEnd, bytes, text, reader, byteLength, textLength] := row
    | throw (IO.userError "expected inputs state and replacement fixture")
  let s : State := ⟨oldBytes, oldString.toNat, oldReader.toNat, position, atEnd = 1⟩
  let (kind, length, initialized) := init s reader.toNat bytes text.toNat byteLength.toNat textLength.toNat
  let (bk, bs) := newBytes s bytes
  let (sk, ss) := newString s text.toNat
  let (rk, rs) := newReader s reader.toNat
  return s!"{render (clear s)} | {kind} {length} {render initialized} | {bk} {render bs} | {rk} {render rs} | {sk} {render ss}"
