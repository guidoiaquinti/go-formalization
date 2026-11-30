import GoLean.Runtime.BoolToInt

def main : IO Unit := do
  for value in [false, true] do
    IO.println (GoLean.Runtime.boolToInt value)
