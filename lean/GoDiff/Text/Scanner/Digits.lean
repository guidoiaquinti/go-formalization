import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.Digits

open GoLean.Text.Scanner

def main : IO Unit := runTuple fun row => do
  let mode :: base :: count :: invalid :: first :: rest := row
    | throw (IO.userError "expected scanner digit stream")
  let s : RuneLookahead := ⟨first,rest,0,0,[]⟩
  let (next,bad,flags,escape) :=
    if mode == 0 then let (next,bad,flags) := digits s base invalid
                      (next,bad,flags,false)
    else let (next,escape) := scanDigits s base count.toNat
         (next,invalid,0,escape)
  let events := next.errorLog ++ if escape then [3] else []
  let remaining := next.input.map (fun x => if x == -3 then 65533 else x)
  return s!"{next.cached}|{bad}|{flags}|{String.intercalate "," (events.map toString)}|{String.intercalate "," (remaining.map toString)}"
