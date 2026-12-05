import GoLean.IO.TeeReader

open GoLean.IO

def main : IO Unit := do
  let result := teeReaderRead 3 (some 91) (fun count => (count, some 92))
  if result != (3, some 92) then
    throw (IO.userError s!"count-sensitive write yielded {repr result}, expected (3, some 92)")
