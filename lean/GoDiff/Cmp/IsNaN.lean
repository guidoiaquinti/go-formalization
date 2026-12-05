import GoLean.Cmp.IsNaN

open GoLean.Cmp

private def row (line : String) : Option Bool := do
  let [kind, operand] := line.trimAscii.toString.splitOn " " | none
  let bits ← operand.toNat?
  match kind with
  | "i" => return unequalToSelf (· == ·) bits
  | "f32" =>
    let x := Float32.ofBits bits.toUInt32
    return unequalToSelf (· == ·) x
  | "f64" =>
    let x := Float.ofBits bits.toUInt64
    return unequalToSelf (· == ·) x
  | _ => none

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let line ← stdin.getLine
    if line.isEmpty then break
    let some result := row line | throw (IO.userError s!"invalid cmp.isNaN row: {line}")
    stdout.putStrLn (toString result)
