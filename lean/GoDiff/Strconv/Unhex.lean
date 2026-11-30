import GoLean.Strconv.Unhex

def main : IO Unit := do
  for n in [:256] do
    let (v, ok) := GoLean.Strconv.unhex (UInt8.ofNat n)
    IO.println s!"{v} {ok}"
