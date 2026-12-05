import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base64.Filter

open GoLean.Encoding.Base64

def main : IO Unit := runTuple fun row => do
  let offset :: firstError :: secondError :: split :: bytes := row
    | throw (IO.userError "expected offset, errors, split and bytes")
  let bytes := bytes.map Int.toNat
  let (buffer, count, error, calls) := newlineRead (List.replicate 8 165)
    [⟨bytes.take split.toNat, firstError.toNat⟩, ⟨bytes.drop split.toNat, secondError.toNat⟩, ⟨[],1⟩]
  let output := String.intercalate " " (buffer.map toString)
  return s!"{count} {error} {calls} {output} / {corruptInputError (BitVec.ofInt 64 offset)}"
