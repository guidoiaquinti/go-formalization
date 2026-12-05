import GoLean.Cmp.Less

open GoLean.Cmp

private def parseBytes (text : String) : Option (List Int) :=
  if text == "-" then some [] else
    (text.splitOn ",").mapM fun part => do
      let byte ← part.toNat?
      if byte < 256 then some (Int.ofNat byte) else none

private def row (line : String) : Option Bool := do
  let [kind, x, y] := line.trimAscii.toString.splitOn " " | none
  match kind with
  | "i" => return lessOrdered (fun _ => false) (fun a b : Int => decide (a < b)) (← x.toInt?) (← y.toInt?)
  | "s" => return lessOrdered (fun _ => false) (fun a b => decide (GoLean.Slices.sliceCompare GoLean.Slices.compareInt a b < 0)) (← parseBytes x) (← parseBytes y)
  | "f32" =>
    let a := Float32.ofBits (← x.toNat?).toUInt32
    let b := Float32.ofBits (← y.toNat?).toUInt32
    return lessOrdered Float32.isNaN (fun a b => decide (a < b)) a b
  | "f64" =>
    let a := Float.ofBits (← x.toNat?).toUInt64
    let b := Float.ofBits (← y.toNat?).toUInt64
    return lessOrdered Float.isNaN (fun a b => decide (a < b)) a b
  | _ => none

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let line ← stdin.getLine
    if line.isEmpty then break
    let some result := row line | throw (IO.userError s!"invalid cmp.Less row: {line}")
    stdout.putStrLn (toString result)
