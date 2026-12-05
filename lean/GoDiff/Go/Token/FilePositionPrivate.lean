import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FilePosition

open GoLean.Go.Token

def main : IO Unit := runTuple fun row => do
  let [bits, base, size, offset, pos, adjusted, withLines, altColumn] := row
    | throw (IO.userError "expected private position fixture")
  let starts : List Int := if withLines == 1 then [0, 2] else []
  let infos : List LineInfo := if size > 1 then [⟨1, 2, 20, altColumn⟩] else []
  let p := filePositionInternal bits.toNat base size 1 pos starts infos (adjusted == 1)
  let fixed := fileFixOffset size offset
  let directOffset := if offset < 0 then -1 else fixed
  let unpacked := fileUnpack 1 directOffset starts infos (adjusted == 1)
  let searchTable := if size = 0 then [] else [-2, 1, 1, 4].map (fun off => ⟨off, 0, 0, 0⟩)
  let index := searchLineInfos searchTable offset
  return s!"{fixed} {p.filename} {p.offset} {p.line} {p.column} {unpacked.filename} {unpacked.line} {unpacked.column} {index}"
