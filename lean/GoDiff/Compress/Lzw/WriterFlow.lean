import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Lzw.WriterFlow
import GoLean.Compress.Lzw.WriterState

open GoLean.Compress.Lzw

private def describe (s : WriterFlow) : String :=
  let codes := String.intercalate "," (s.attempted.map fun (width, code) => s!"{width}:{code}")
  let ordered := s.dictionary.mergeSort (fun a b => a.1 ≤ b.1)
  let entries := String.intercalate "," (ordered.map fun (key, code) => s!"{key}:{code}")
  let fields := s!"{s.width} {s.hi} {s.overflow} {s.saved.getD 4294967295} {s.error} {s.bits}"
  s!"{fields} [{codes}] [{entries}] {s.finalByte.getD 256} {if s.flushed then 1 else 0}"

def main : IO Unit := runTuple fun row => do
  let op :: args := row | throw (IO.userError "expected operation")
  if op = 3 then
    let [sink, order, width] := args | throw (IO.userError "expected constructor arguments")
    let s := newWriter sink.toNat order width
    return s!"{s.sink} {s.order} {s.implementation} {s.literalWidth} {s.width} {s.hi} {s.overflow} {s.saved} {s.error}"
  let lw :: mode :: msb :: fail :: pending :: extra :: payload := args
    | throw (IO.userError "expected writer flow state")
  let fresh := WriterFlow.fresh lw.toNat
  let initial : WriterFlow :=
    if mode = 1 then
      {fresh with saved := some 1, dictionary := [(258, fresh.hi + 1)], hi := fresh.hi + 1}
    else if mode = 2 then {fresh with saved := some 1, hi := fresh.overflow - 1}
    else if mode = 3 then
      { fresh with
        saved := some 1
        width := 12
        hi := 4094
        overflow := 4096
        dictionary := [(258, fresh.hi + 1)] }
    else if mode = 4 then {fresh with error := "old"}
    else if mode = 5 then {fresh with error := "closed"}
    else fresh
  let state := { initial with
    msb := msb == 1
    failCode := if fail < 0 then none else some fail.toNat
    pending := pending.toNat
    bits := if pending = 0 then 0 else if msb = 1 then 5 * 2^29 else 5
    failByte := extra == 1
    failFlush := extra == 2 }
  if op = 0 then
    let (count, outcome, next) := writerWrite state (payload.map Int.toNat)
    return s!"{count} {outcome} {describe next}"
  let (outcome, next) := if op = 1 then writerClose state else writerIncHi state
  return s!"{outcome} {describe next}"
