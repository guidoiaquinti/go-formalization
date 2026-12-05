import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FileContentMerge

open GoLean.Go.Token

private def render (lines : Option (List Int)) : String :=
  match lines with
  | none => "nil"
  | some offsets => "[" ++ String.intercalate "," (offsets.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let line :: present :: length :: payload := row | throw (IO.userError "expected line and file content")
  let content := payload.take length.toNat
  let offsets := payload.drop length.toNat
  let (outcome, merged) := fileMergeLine (if present = 0 then none else some offsets) line
  return s!"{render ((fileSetLinesForContent (content.map Int.toNat)).map (List.map Int.ofNat))} {outcome} {render merged}"
