import GoLean.Runtime.ProfileDefault

open GoLean.Runtime.ProfileDefault

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | ["set", current, startup, native] =>
      output.putStrLn (toString (setDefaultGOMAXPROCS current.toNat! startup.toNat! native.toNat!))
    | ["profile", records, size] =>
      let (n, ok, copied) := goroutineProfile records.toNat! size.toNat!
      output.putStrLn s!"{n} {ok} {copied}"
    | _ => throw (IO.userError s!"bad fixture row: {row}")
