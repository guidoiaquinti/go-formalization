import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FilePosition

open GoLean.Go.Token

private def readInfos : List Int → List LineInfo
  | offset :: name :: line :: column :: rest => ⟨offset, name, line, column⟩ :: readInfos rest
  | _ => []

private def render (p : ResolvedPosition) : String :=
  s!"{p.filename},{p.offset},{p.line},{p.column}"

def main : IO Unit := runTuple fun row => do
  let bits :: base :: size :: pos :: count :: payload := row
    | throw (IO.userError "expected file position fixture")
  let starts := payload.take count.toNat
  let infos := readInfos (payload.drop count.toNat)
  let original := filePositionFor bits.toNat base size 1 pos starts infos false
  let adjusted := filePositionFor bits.toNat base size 1 pos starts infos true
  let defaultView := filePosition bits.toNat base size 1 pos starts infos
  let line := fileLine bits.toNat base size 1 pos starts infos
  return s!"{render original} {render adjusted} {render defaultView} {line}"
