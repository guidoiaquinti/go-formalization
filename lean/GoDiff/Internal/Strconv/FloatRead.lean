import GoLean.Internal.Strconv.ComplexRead
import GoDiff.Math.Bits.Tuple

open GoLean.Internal.Strconv.FloatRead
open GoLean.Internal.Strconv.ComplexRead

private def status : Error → String
  | .ok => "ok"
  | .syntax => "syntax"
  | .range => "range"

private def pair (r : Nat × Error) : String := s!"{r.1}:{status r.2}"

private def readWire (r : Read) : String :=
  s!"{r.mantissa},{r.exponent},{r.negative},{r.truncated},{r.hex},{r.consumed},{r.ok}"

private def parsed (r : Parsed) : String := s!"{r.bits}:{r.consumed}:{status r.error}"

def main : IO Unit := runTuple fun row => do
  let rawWord :: e :: neg :: trunc :: e32 :: e64 :: p32 :: p64 :: bits :: dp :: n :: nInput :: complexWidth :: rest := row
    | throw (IO.userError "expected float read fixture")
  let word ← wordInput 64 rawWord
  let decimal := (rest.take n.toNat).map Int.toNat
  let input := ((rest.drop n.toNat).take nInput.toNat).map Int.toNat
  let complex := (rest.drop (n.toNat + nInput.toNat)).map Int.toNat
  let d : GoLean.Internal.Strconv.DecimalText.Decimal := ⟨decimal,n.toNat,dp,neg != 0,false⟩
  let a := atof32exact word.toNat e32 (neg != 0)
  let b := atof64exact word.toNat e64 (neg != 0)
  let raw := publicParseFloat input bits
  let wrap := match raw.2 with
    | none => "ok"
    | some (bytes, issue) => status issue ++ ":" ++ String.intercalate "," (bytes.map toString)
  let cmp := parseComplex complex complexWidth
  let publicCmp := publicParseComplex complex complexWidth
  let cmpWire := fun (r : Value) => s!"{r.real},{r.imaginary},{status r.error}"
  let publicSource := publicCmp.2.map (fun bytes => ":" ++ String.intercalate "," (bytes.map toString))
  return String.intercalate "|" [
    readWire (readFloat input), parsed (atof32 input), parsed (atof64 input),
    parsed (parseFloatPrefix input bits), pair (parseFloat input bits), s!"{raw.1}:{wrap}",
    s!"{a.1}:{a.2}", s!"{b.1}:{b.2}", pair (atofHex word.toNat e (neg != 0) (trunc != 0) true),
    pair (atofHex word.toNat e (neg != 0) (trunc != 0) false),
    pair (parseFloat32 word p32 (neg != 0)), pair (parseFloat64 word p64 (neg != 0)),
    pair (decimalFloatBits d true), pair (decimalFloatBits d false),
    cmpWire cmp, cmpWire publicCmp.1 ++ publicSource.getD ""]
