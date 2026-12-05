import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base32.Filter

open GoLean.Encoding.Base32

private def render (bytes : List Nat) := String.intercalate " " (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let offset :: firstError :: secondError :: split :: bytes := row
    | throw (IO.userError "expected offset, errors, split and bytes")
  let bytes := bytes.map Int.toNat
  let first := bytes.take split.toNat
  let (buffer, count, error, calls) := newlineRead (List.replicate 8 165)
    [⟨first, firstError.toNat⟩, ⟨bytes.drop split.toNat, secondError.toNat⟩, ⟨[],1⟩]
  let (separate,n) := stripNewlinesInto (List.replicate 8 165) first
  let (inPlace,m) := stripNewlinesInto first first
  return s!"{count} {error} {calls} {render buffer} / {n} {render separate} / {m}:{render inPlace} / {corruptInputError (BitVec.ofInt 64 offset)}"
