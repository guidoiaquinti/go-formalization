import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.IsSent

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let field ← match row with
    | [-2] => pure none
    | kind :: depth :: raw => do
      let name ← raw.mapM (fun byte => return (← wordInput 8 byte).toNat)
      let view := if kind = -1 then none
        else
          let base := if kind = 0 then FieldBaseKind.channel
            else if kind = 1 then .function else .other
          some (depth.toNat.rec (FieldTypeView.base base) fun _ typ => .pointer typ)
      pure (some (name, view))
    | _ => throw (IO.userError "expected field kind, depth and name")
  return (gobIsSent field).map toString |>.getD "panic"
