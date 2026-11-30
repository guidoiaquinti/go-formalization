import GoLean.Time.CivilParse
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def wire : Option CivilParseResult → String
  | none => "bad"
  | some r => s!"{r.wall.words.wall.toNat},{r.wall.words.ext.toNat},{r.wall.loc},{r.offset}"

def main : IO Unit := runTuple fun row => do
  let width :: kind :: offset :: raw := row | throw (IO.userError "expected civil layout and value")
  let layout : CivilLayout := match kind with
    | 0 => .date | 1 => .clock | 2 => .dateClock | 3 => .meridiem | 4 => .namedZone | _ => .numericZone
  let fixedLocal : CivilParseLocation := ⟨2,offset,[84,83,84]⟩
  let fallback : CivilParseLocation := ⟨4,-1234,[68,69,70]⟩
  let value := raw.map Int.toNat
  return s!"{wire (timeParse width.toNat layout value fixedLocal)}|{wire (timeParseInLocation width.toNat layout value fixedLocal)}|{wire (parseCivilLayout width.toNat layout value fallback fixedLocal)}"
