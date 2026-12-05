import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FileLineInfo

open GoLean.Go.Token

private def render (infos : List LineInfo) : String :=
  "[" ++ String.intercalate ";" (infos.map fun i => s!"{i.offset},{i.filename},{i.line},{i.column}") ++ "]"

def main : IO Unit := runTuple fun row => do
  let [size, present, last, offset, filename, line, column] := row
    | throw (IO.userError "expected line info fixture")
  let previous : List LineInfo := if present = 1 then [⟨last, 0, 7, 9⟩] else []
  let legacy := fileAddLineInfo size previous offset filename line
  let updated := fileAddLineColumnInfo size previous ⟨offset, filename, line, column⟩
  return s!"{render legacy} {render updated}"
