import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.ReaderTransfer

open GoLean.Bufio

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def render (result : Nat × Nat × Nat × ReaderTransfer) : String :=
  let (panic, n, err, s) := result
  let b := s.reader
  s!"{panic} {n} {err} {b.r} {b.w} {b.error} {b.lastByte} {b.lastRune} {bytes b.buffer} {bytes b.feed.calls} {String.intercalate "," (s.writes.map bytes)} {s.delegated}"

def main : IO Unit := runTuple fun row => do
  let size :: start :: finish :: sticky :: length :: chunk :: idle :: terminal ::
      writerTo :: readerFrom :: delegateCount :: delegateError :: plans := row
    | throw (IO.userError "expected reader transfer fixture")
  let feed : ReaderFeed := ⟨(List.range length.toNat).map (· + 128), chunk.toNat, idle.toNat, terminal.toNat, []⟩
  let buf : BufferedReader := ⟨List.range size.toNat, start.toNat, finish.toNat, sticky.toNat, 65, 1, feed⟩
  let s : ReaderTransfer := ⟨buf, plans.map Int.toNat, [], writerTo = 1, readerFrom = 1,
    delegateCount.toNat, delegateError.toNat, 0⟩
  return s!"{render (readerWriteTo s)} | {render (readerWriteBuf s)}"
