import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.PositionIsValid

def main : IO Unit := runTuple fun row => do
  let [present, filename, offset, line, column] := row
    | throw (IO.userError "expected position fixture")
  let pos : Option GoLean.Go.Token.Position :=
    if present = 0 then none
    else some ⟨if filename = 0 then "" else "C:/fixture.go", offset, line, column⟩
  match pos with
  | none => return "panic | -"
  | some p =>
    let valid := (GoLean.Go.Token.positionIsValid pos).getD false
    return s!"{valid} | {GoLean.Go.Token.positionString p}"
