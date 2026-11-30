import GoLean.Compiler.SyntaxPositionDisplay
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.SyntaxPositionMetadata
open GoLean.Compiler.SyntaxPositionDisplay

private def wire (p : Position) : String := s!"{p.base}:{p.line}:{p.column}"

def main : IO Unit := runTuple fun row => do
  let [pick,second,aLine,aCol,rLine,rCol,pLine,pCol,qLine,qCol,trim,raw,name] := row |
    throw (IO.userError "expected display position metadata")
  let f := newTrimmedFileBase 1 "main.go" (trim != 0)
  let b := lineBase (makePos 1 aLine.toNat aCol.toNat) "other.go" (trim == 0) rLine.toNat rCol.toNat
  let c := lineBase (makePos 2 aLine.toNat aCol.toNat) "other.go" false rLine.toNat rCol.toNat
  let d := lineBase (makePos 0 aLine.toNat aCol.toNat) "é.go" true rLine.toNat rCol.toNat
  let bs := [none,some f,some b,some c,some d]
  let position := fun id line column : Nat =>
    let anchor := if id < 2 then makePos 0 0 0 else makePos 0 aLine.toNat aCol.toNat
    makePos id (line+anchor.line) (column+anchor.column)
  let p := position pick.toNat pLine.toNat pCol.toNat
  let q := position second.toNat qLine.toNat qCol.toNat
  let chosen := (bs[pick.toNat]?).join
  let names := ["","main.go","other.go","é.go"]
  return String.intercalate "|" [toString (sat32 raw.toNat),s!"{wire f.anchor}:{f.filename}:{f.line}:{f.column}:{f.trimmed}",
    toString (baseIsFile pick.toNat chosen),wire (basePos chosen),baseFilename chosen,
    toString (baseLine chosen),toString (baseCol chosen),toString (baseTrimmed chosen),
    renderPosition ⟨names[name.toNat]?.getD "",pLine.toNat,pCol.toNat⟩,
    positionString p bs,toString (positionCmp p q bs)]
