import GoLean.Runtime.MemProfileInUse

open GoLean.Runtime.MemProfileInUse

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | [ab, fb, ao, fo] =>
      let r := Counters.mk (Int64.ofInt ab.toInt!) (Int64.ofInt fb.toInt!)
        (Int64.ofInt ao.toInt!) (Int64.ofInt fo.toInt!)
      output.putStrLn s!"{(inUseBytes r).toInt} {(inUseObjects r).toInt}"
    | _ => throw (IO.userError s!"bad memory accounting row {row}")
