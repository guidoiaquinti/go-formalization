import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Zlib.ReaderFlow

open GoLean.Compress.Zlib

def main : IO Unit := runTuple fun row => do
  let sticky :: inflateError :: terminal :: closeError :: length :: bytes := row
    | throw (IO.userError "expected errors, decoded length, decoded bytes and trailer")
  let output := (bytes.take length.toNat).map (fun b => UInt8.ofNat b.toNat)
  let trailer := (bytes.drop length.toNat).map Int.toNat
  let initial : ReadFlow := ⟨1,[1,2,3,4],sticky.toNat⟩
  let (state,written,consumed) := readerRead initial (fun _ => (output,inflateError.toNat))
    (fun _ => (trailer,terminal.toNat))
  let (closed,called) := readerClose state (fun _ => closeError.toNat)
  let dst := written.map UInt8.toNat ++ List.replicate (length.toNat+2-written.length) 165
  let scratch := String.intercalate "," (state.scratch.map toString)
  let data := String.intercalate " " (dst.map toString)
  let calls := if sticky == 0 then 1 else 0
  return s!"{written.length} {state.error} {calls} {consumed} {state.digest.toNat} {scratch} {data} / {closed.error} {called}"
