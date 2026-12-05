import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.Identifier

open GoLean.Text.Scanner

def main : IO Unit := runTuple fun row => do
  let mode :: custom :: ch :: index :: data := row
    | throw (IO.userError "expected scanner identifier input")
  let predicate : Option (Int → Int → Bool) :=
    if custom == 0 then none
    else if custom == 1 then some (fun r i => r == 45 || (i % 3 != 0 && r != 0))
    else some (fun _ _ => false)
  if mode == 0 then
    let (accept,called) := isIdentRune predicate ch index
    return s!"{accept}|{called}"
  let (next,calls) := scanIdentifier predicate ⟨ch,data,0,0,[]⟩
  let rest := next.input.map (fun v => if v == -3 then 65533 else v)
  return s!"{next.cached}|{String.intercalate "," (calls.map (fun (c,i) => s!"{c}:{i}"))}|{String.intercalate "," (next.errorLog.map toString)}|{String.intercalate "," (rest.map toString)}"
