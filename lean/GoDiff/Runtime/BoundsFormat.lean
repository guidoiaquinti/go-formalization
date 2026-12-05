import GoLean.Runtime.BoundsFormat

open GoLean.Runtime.BoundsFormat

def marker (_ : Unit) : String := "returned"

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match (row.dropEnd 1).toString.splitOn "|" with
    | ["d", initial, value, signed] =>
      output.putStrLn (appendIntStr initial value.toInt! (signed == "true"))
    | [kind, code, x, y, signed] =>
      if kind != "b" && kind != "p" then throw (IO.userError s!"bad bounds row {row}")
      output.putStrLn (boundsError code.toNat! x.toInt! y.toNat! (signed == "true") ++
        "|" ++ marker (boundsRuntimeError code.toNat!))
    | ["a", message, addr] =>
      let fixture := AddressError.mk message addr.toNat!
      output.putStrLn s!"{address fixture}|{addressError fixture}|{marker (addressRuntimeError fixture)}"
    | ["m", message] =>
      output.putStrLn (marker (plainRuntimeError message))
    | _ => throw (IO.userError s!"bad fixture row {row}")
