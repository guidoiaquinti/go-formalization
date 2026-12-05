import GoLean.Runtime.SchedulerQueries

open GoLean.Runtime.SchedulerQueries

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | ["set", current, requested] =>
      let (previous, next) := gomaxprocs current.toNat! requested.toInt!
      output.putStrLn s!"{previous} {next}"
    | ["cpu", startup] => output.putStrLn s!"{numCPU startup.toNat!}"
    | ["goroutine", all] => output.putStrLn s!"{numGoroutine all.toNat! 0 0}"
    | _ => throw (IO.userError s!"bad fixture row: {row}")
