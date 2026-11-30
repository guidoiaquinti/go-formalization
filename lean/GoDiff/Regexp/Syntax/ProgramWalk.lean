import GoLean.Regexp.Syntax.ProgramWalk
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.ProgramWalk

private def instructions : Nat → List Int → Array Inst → Option (Array Inst)
  | 0, [], result => some result
  | fuel + 1, op :: out :: arg :: count :: fields, result =>
    if count < 0 || fields.length < count.toNat then none
    else
      let i : Inst := ⟨op.toNat, out.toNat, arg.toNat, (fields.take count.toNat).toArray⟩
      instructions fuel (fields.drop count.toNat) (result.push i)
  | _, _, _ => none

def main : IO Unit := runTuple fun row => do
  let tag :: start :: query :: size :: fields := row
    | throw (IO.userError "expected operation, start index, query and instructions")
  let some p := instructions size.toNat fields #[]
    | throw (IO.userError "invalid instruction vector")
  if tag == 0 then
    let some i := p[0]? | throw (IO.userError "missing rune instruction")
    return s!"{matchRunePos i query}|{matchRune i query}"
  else
    let entry := (start % 2^32).toNat
    let skipped := (skipNop p entry).map toString |>.getD "bounds"
    let cond := (startCond p entry).map toString |>.getD "bounds"
    let literal := match programPrefix p entry with
      | none => "bounds"
      | some (text, complete) =>
        String.intercalate "," (text.toUTF8.data.toList.map fun (byte : UInt8) => toString byte.toNat) ++ s!":{complete}"
    return s!"{skipped}|{literal}|{cond}"
