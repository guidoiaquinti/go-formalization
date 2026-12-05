import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.TimeValues

open GoLean.Encoding.ASN1

def main : IO Unit := runTuple fun row => do
  match row with
  | [op,year,month,day,hour,minute,second,zone] =>
    if op = 0 || op = 1 then
      let value : LocalTime := ⟨year,month.toNat,day.toNat,hour.toNat,minute.toNat,second.toNat,zone⟩
      let result := if op = 0 then makeUTCTime value else makeGeneralizedTime value
      return match result with
        | .ok text => s!"{text.length}:{text}"
        | .error problem => problem
    else throw (IO.userError "incomplete timestamp")
  | op :: bytes =>
    let data := bytes.map Int.toNat
    let result := if op = 2 then parseUTCTime data else parseGeneralizedTime data
    let some (t,ns) := result | throw (IO.userError "noncanonical timestamp")
    return s!"{t.year} {t.month} {t.day} {t.hour} {t.minute} {t.second} {ns} {t.zoneSeconds}"
  | _ => throw (IO.userError "incomplete time profile")
