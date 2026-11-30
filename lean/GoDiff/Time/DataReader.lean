import GoLean.Time.DataReader
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def octets (raw : List Nat) := String.intercalate "," (raw.map toString)

private def slice : Option (List Nat) → String
  | none => "nil"
  | some raw => "data:" ++ octets raw

private def state (r : DataReader) := s!"{slice r.remaining}:{r.failed}"

private def number (result : Option Nat × DataReader) : String :=
  s!"{result.1.map toString |>.getD "bad"}:{state result.2}"

def main : IO Unit := runTuple fun row => do
  let width :: count :: nilInput :: sticky :: raw := row | throw (IO.userError "expected stream fields")
  let input := raw.map Int.toNat
  let r : DataReader := ⟨if nilInput != 0 then none else some input,sticky != 0⟩
  let read := match dataRead r count with
    | none => s!"panic:{state r}"
    | some (bytes,rest) => s!"{slice bytes}:{state rest}"
  let (rest,after) := dataRest r
  return String.intercalate "|" [read, s!"{slice rest}:{state after}",number (dataBig4 r),
    number (dataBig8 r),number (dataByte r),toString (getLittle2 input),
    toString (getLittle4 width.toNat input),octets (byteString input),octets (fileSizeError input)]
