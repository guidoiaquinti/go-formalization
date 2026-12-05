import GoLean.Runtime.ProfileRecordCopy

open GoLean.Runtime.ProfileRecordCopy

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | size :: alloc :: free :: count :: cycles :: raw =>
      let stack := raw.map String.toNat!
      let mem := copyMemProfileRecord (Int64.ofInt size.toInt!) (Int64.ofInt alloc.toInt!)
        (Int64.ofInt free.toInt!) stack
      let block := copyBlockProfileRecord (Int64.ofInt count.toInt!) (Int64.ofInt cycles.toInt!) stack
      let memCounters := s!"{mem.allocBytes.toInt} {mem.freeBytes.toInt} {mem.allocObjects.toInt} {mem.freeObjects.toInt}"
      let blockCounters := s!"{block.count.toInt} {block.cycles.toInt}"
      output.putStrLn (memCounters ++ "|" ++ blockCounters ++ "|" ++
        String.intercalate " " (mem.slots.map toString) ++ "|" ++
        String.intercalate " " (block.slots.map toString))
    | _ => throw (IO.userError s!"bad profile record fixture: {row}")
