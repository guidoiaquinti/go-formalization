import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.TraceHandler

open GoLean.Net.Url GoLean.Internal.Trace.Traceviewer

private def fields : List Nat → List Int → IO (List ValuesEntry)
  | [], _ => pure []
  | key :: keys, size :: raw => do
    let value ← (raw.take size.toNat).mapM (wordInput 8)
    let rest ← fields keys (raw.drop size.toNat)
    return (if size < 0 then rest else ([BitVec.ofNat 8 key], some [value]) :: rest)
  | _ , [] => throw (IO.userError "missing value length")

def main : IO Unit := runTuple fun row => do
  let form ← if row == [-1] then pure (.error "invalid URL escape \"%GG\"")
    else if row == [-2] then pure (.ok (some [([122], some [[112], [113]])]))
    else ((fun entries => Except.ok (some entries)) <$>  fields [122, 97, 98] row)
  let (status, body) := traceHandler "/jsontrace?" "" form
  return s!"{status}|{(body.dropEnd (if status == 500 then 1 else 0)).toString}"
