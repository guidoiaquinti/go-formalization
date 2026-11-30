import GoLean.Compiler.SyntaxPositionMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.SyntaxPositionMetadata

private def positionWire (p : Position) : String := s!"{p.base}:{p.line}:{p.column}"
private def baseWire (b : PositionBase) : String :=
  s!"{positionWire b.anchor}:{b.filename}:{b.line}:{b.column}:{b.trimmed}"

def main : IO Unit := runTuple fun row => do
  let [pick, anchorLine, anchorCol, baseLine, baseCol, line, col, trim] := row |
    throw (IO.userError "expected source position fixture")
  let f := fileBase 1 "original.go"
  let b := lineBase (makePos 1 anchorLine.toNat anchorCol.toNat) "mapped.go" (trim != 0)
    baseLine.toNat baseCol.toNat
  let c := lineBase (makePos 2 anchorLine.toNat anchorCol.toNat) "nested.go" (trim == 0)
    baseLine.toNat baseCol.toNat
  let d := lineBase (makePos 0 anchorLine.toNat anchorCol.toNat) "detached.go" false
    baseLine.toNat baseCol.toNat
  let bs := [none,some f,some b,some c,some d]
  let id := pick.toNat
  let bb := (bs[id]?).join
  let anchor := if id < 2 then makePos 0 0 0 else makePos 0 anchorLine.toNat anchorCol.toNat
  let p := makePos id (anchor.line+line.toNat) (anchor.column+col.toNat)
  return String.intercalate "|" [positionWire p,positionWire (posPos p),toString (posKnown p),
    toString (posBase p),toString (posLine p),toString (posCol p),toString (posFileBase p bs),
    relFilename bb,toString (relLine p bb),toString (relCol p bb),baseWire f,
    String.intercalate "/" ([b,c,d].map baseWire)]
