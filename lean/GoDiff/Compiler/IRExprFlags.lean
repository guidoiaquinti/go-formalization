import GoLean.Compiler.IRExprFlags

open GoLean.Compiler.IRExprFlags

def main : IO Unit := do
  for number in [:256] do
    let word := BitVec.ofNat 8 number
    for value in [false, true] do
      let cases := List.range 5 |>.map fun bit =>
        s!"{exprFlag word bit}:{(setExprFlag word bit value).toNat}"
      IO.println (String.intercalate " " (cases ++ [toString (markExprNonNil word).toNat]))
