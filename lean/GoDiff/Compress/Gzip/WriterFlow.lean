import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Gzip.WriterFlow

open GoLean.Compress.Gzip

private def render (state : Flow) (count : Nat) : String :=
  let buffer := String.intercalate "," (state.buf.map toString)
  s!"{count} {state.header} {state.closed} {state.error} {state.digest.toNat} {state.size.toNat} {buffer}"

def main : IO Unit := runTuple fun row => do
  let header :: closed :: sticky :: failAt :: count :: writeError :: flushError ::
    closeError :: trailerError :: metadata :: bytes := row
    | throw (IO.userError "expected writer state, scripted errors, metadata and data")
  let fields : Fields := ⟨0,255,42,if metadata == 0 then none else some [1,2],
    if metadata == 0 then [] else [65], if metadata == 0 then [] else [233]⟩
  let state : Flow := ⟨header != 0,closed != 0,sticky.toNat,7,9,[1,2,3,4,5,6,7,8,9,10],[]⟩
  let sink := fun i (_ : Bool) (_ : List Nat) => Int.ofNat i == failAt
  let (written,n) := writerWrite fields sink state (bytes.map (fun b => UInt8.ofNat b.toNat))
    (fun _ => (count.toNat,writeError.toNat))
  let flushed := writerFlush fields sink state (fun _ => flushError.toNat)
  let closed := writerClose fields sink state (fun _ => closeError.toNat) (fun _ => trailerError != 0)
  return s!"{render written n} / {render flushed 0} / {render closed 0}"
