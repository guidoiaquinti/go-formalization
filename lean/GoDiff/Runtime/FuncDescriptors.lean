import GoLean.Runtime.FuncDescriptors

open GoLean.Runtime.FuncDescriptors

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | [descriptor, low, high, ordinary, inlineLine] =>
      let ptr := descriptor.toNat!
      let (info, inModule) := funcInfo ptr low.toNat! high.toNat!
      output.putStrLn s!"{raw ptr} {info} {inModule} {startLine ordinary.toNat! inlineLine.toNat?}"
    | _ => throw (IO.userError s!"bad fixture row: {row}")
