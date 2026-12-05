import GoLean.Runtime.ErrorFormat

open GoLean.Runtime.ErrorFormat

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match (row.dropEnd 1).toString.splitOn "|" with
    | ["a", _, iface, concrete, asserted, missing, pkg] =>
      let opt := fun s : String => if s.isEmpty then none else some s
      output.putStrLn (assertionError (opt iface) (opt concrete) asserted missing (pkg == "same"))
    | ["e", value] => output.putStrLn (errorString value)
    | ["p", value] => output.putStrLn (plainError value)
    | ["i", size, value] =>
      let (offset, suffix) := itoa size.toNat! value.toNat!
      output.putStrLn s!"{offset}:{suffix}"
    | _ => throw (IO.userError s!"bad fixture row: {row}")
