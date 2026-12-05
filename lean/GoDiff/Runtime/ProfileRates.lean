import GoLean.Runtime.ProfileRates

open GoLean.Runtime.ProfileRates

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | ["block", rate, ticks] =>
      output.putStrLn (toString (setBlockProfileRate rate.toInt! ticks.toNat!))
    | ["fraction", previous, rate] =>
      let (old, next) := setMutexProfileFraction previous.toNat! rate.toInt!
      output.putStrLn s!"{old} {next}"
    | ["mutex", records, size] =>
      let (n, ok, written) := mutexProfile records.toNat! size.toNat!
      output.putStrLn s!"{n} {ok} {written}"
    | ["cpu"] =>
      match cpuProfile with
      | .error msg => output.putStrLn msg
      | .ok _ => output.putStrLn "returned"
    | _ => throw (IO.userError s!"bad fixture row: {row}")
