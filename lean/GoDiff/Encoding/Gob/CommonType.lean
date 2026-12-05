import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.CommonType

open GoLean.Encoding.Gob

private def hex (data : List UInt8) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b.toNat / 16),digit (b.toNat % 16)])

def main : IO Unit := runTuple fun row => do
  let oldId :: newId :: mapMode :: bytes := row | throw (IO.userError "incomplete CommonType profile")
  let t : CommonType := ⟨bytes.map (fun b => UInt8.ofNat b.toNat), oldId⟩
  let seen := match mapMode with
    | 0 => none
    | 1 => some []
    | 2 => some [(oldId,false)]
    | _ => some [(oldId,true),((BitVec.ofInt 32 (oldId+1)).toInt,false)]
  let (safe, nextSeen) := commonSafeString t seen
  let updated := commonSetId t newId
  return s!"{commonId t}|{hex (commonName t)}|{hex (commonString t)}|{hex safe}|{commonId updated}|{hex updated.nameBytes}|{nextSeen == seen}"
