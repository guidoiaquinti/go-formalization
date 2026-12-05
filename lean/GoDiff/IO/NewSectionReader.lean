import GoDiff.Math.Bits.Tuple
import GoLean.IO.NewSectionReader

def main : IO Unit := runTuple fun row => do
  let [reader, offset, length] := row | throw (IO.userError "expected reader, offset and length")
  let state := GoLean.IO.newSectionReader reader offset length
  let moved := { state with offset := -state.offset - 1 }
  let (outerReader, outerOffset, outerLength) := GoLean.IO.sectionReaderOuter moved
  let size := GoLean.IO.sectionReaderSize moved
  return s!"{state.reader} {state.base} {state.offset} {state.limit} {state.length} | {size} | {outerReader} {outerOffset} {outerLength}"
