import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScanComplex

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

private def parseEntries : List Int → List (List Nat × Nat × Nat)
  | length :: word :: status :: raw =>
    let bytes := (raw.take length.toNat).map Int.toNat
    (bytes, word.toNat, status.toNat) :: parseEntries (raw.drop length.toNat)
  | _ => []
termination_by input => input.length
decreasing_by simp [List.length_drop]; omega

def main : IO Unit := runTuple fun row => do
  let wordSize :: size :: limit :: verb :: length :: raw := row
    | throw (IO.userError "expected fmt complex scan input")
  let text := (raw.take length.toNat).map Int.toNat
  let entries := parseEntries (raw.drop length.toNat)
  let parse : FloatParseBoundary := fun bytes bits =>
    if bits != size.toNat/2 then (0, 3)
    else match entries.find? (fun entry => entry.1 == bytes) with
      | some (_, word, status) => (word, status)
      | none => (0, 3)
  match ssScanComplex parse wordSize.toNat size.toNat limit.toNat verb text with
  | .ok (real, imag) => return toString real ++ "," ++ toString imag
  | .error (.verb message) => return "verb," ++ hex message
  | .error .eof => return "eof"
  | .error .syntax => return "syntax"
  | .error (.conversion name status token) =>
    return String.intercalate "," [name, toString status, hex token]
