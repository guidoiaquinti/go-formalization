import GoLean.Strconv.ParseIntegers
import GoDiff.Math.Bits.Tuple

open GoLean.Strconv
open GoLean.Strconv.ParseIntegers

private def statusWire : Status → String
  | .ok => "ok"
  | .range => "range"
  | .syntax => "syntax"
  | .base => "base"
  | .size => "size"

private def bytesWire (data : List UInt8) : String :=
  String.intercalate "," (data.map fun b => toString b.toNat)

private def wrappedWire [ToString α] (r : α × Option (NumError NumberErrors.Cause)) : String :=
  match r.2 with
  | none => s!"{r.1}:ok"
  | some err =>
    let message := (NumberErrors.numErrorError (some err)).getD []
    let cause := match err.err with
      | .range => "range"
      | .syntax => "syntax"
      | .message text => bytesWire text
      | _ => "unexpected error"
    s!"{r.1}:{bytesWire err.func}:{bytesWire err.num}:{cause}:{bytesWire message}"

def main : IO Unit := runTuple fun row => do
  let bits :: base :: size :: rest := row
    | throw (IO.userError "expected integer parser fixture")
  let s := rest.map Int.toNat
  let w := bits.toNat
  let u := parseUint w s base size
  let i := parseInt w s base size
  let a := atoi w s
  return String.intercalate "|" [
    toString (underscoreOK s), s!"{u.1}:{statusWire u.2}", s!"{i.1}:{statusWire i.2}",
    s!"{a.1}:{statusWire a.2}", wrappedWire (publicParseUint w s base size),
    wrappedWire (publicParseInt w s base size), wrappedWire (publicAtoi w s)]
