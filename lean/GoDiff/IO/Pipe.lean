import GoDiff.Math.Bits.Tuple
import GoLean.IO.Pipe

open GoLean.IO

def main : IO Unit := runTuple fun row => do
  let kind :: first :: second :: rest := row | throw (IO.userError "expected pipe profile")
  if kind = 0 then
    let (reader, writer, wr, rd, done, state) := pipe first.toNat
    return s!"{reader} {writer} {wr} {rd} {done} {state.closed} {state.readError.getD 0} {state.writeError.getD 0}"
  else
    let slot (tag : Int) := if tag = 0 then none else some tag.toNat
    let initial : PipeState := ⟨first != 0 || second != 0, slot first, slot second⟩
    if kind = 10 || kind = 11 then
      let failure := slot (rest.headD 0)
      let close := if kind = 10 then pipeCloseRead else pipeCloseWrite
      let (problem, state) := close initial failure
      let (again, final) := close state (some 6)
      return s!"{problem.isNone} {state.closed} {state.readError.getD 0} {state.writeError.getD 0} {again.isNone} {final.closed} {final.readError.getD 0} {final.writeError.getD 0}"
    else if kind = 8 then
      return toString ((onceErrorLoad (slot first)).getD 0)
    else if kind = 9 then
      return s!"{pipeReadCloseError initial} {pipeWriteCloseError initial}"
    else if kind = 7 then
      let stored := onceErrorStore none (slot first)
      let final := onceErrorStore stored (slot second)
      return s!"{stored.getD 0} {final.getD 0}"
    else if kind = 1 || kind = 5 || kind = 6 then
      let (failure, state) := if kind = 1 then pipeReaderClose initial
        else pipeReaderCloseWithError initial (if kind = 5 then some 4 else none)
      let writerError := if state.writeError.isSome then 1 else state.readError.getD 1
      return s!"{failure.isNone} {state.closed} {writerError}"
    else
      let (failure, state) := if kind = 2 then pipeWriterClose initial
        else pipeWriterCloseWithError initial (if kind = 3 then some 4 else none)
      let readerError := if state.readError.isSome then 1 else state.writeError.getD 1
      return s!"{failure.isNone} {state.closed} {readerError}"
