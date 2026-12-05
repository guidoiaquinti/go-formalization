import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Gzip.ReaderFlow

open GoLean.Compress.Gzip

def main : IO Unit := runTuple fun row => do
  let multi :: sticky :: inflate :: closeError :: size :: length :: bytes := row
    | throw (IO.userError "expected flags, errors, initial size, output length and bytes")
  let bytes := bytes.map Int.toNat
  let output := bytes.take length.toNat
  let source := bytes.drop length.toNat
  let initial : ReaderFlow := ⟨0,UInt32.ofNat size.toNat,sticky.toNat,multi != 0⟩
  let result := readerRead initial source [⟨output,inflate.toNat⟩,⟨[],1⟩,⟨[],1⟩]
  let destination := result.output ++ List.replicate (length.toNat+2-result.output.length) 165
  let rendered := String.intercalate " " (destination.map toString)
  let state := result.state
  return s!"{result.output.length} {result.error} {state.error} {result.reads} {result.resets} {source.length-result.rest.length} {state.digest.toNat} {state.size.toNat} {rendered} / {readerClose state (fun _ => closeError.toNat)}"
