import GoLean.Runtime.StartupEnv

open GoLean.Runtime.StartupEnv

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match (row.dropEnd 1).toString.splitOn "|" with
    | "lookup" :: key :: env => output.putStrLn (gogetenv env key)
    | "early" :: env =>
      let (value, supported) := getGodebugEarly true env
      output.putStrLn s!"{value}:{supported}"
    | _ => throw (IO.userError s!"bad fixture row: {row}")
