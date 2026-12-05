import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.TimeEncoding

open GoLean.Encoding.ASN1

private def describe (value : Except String String) : String :=
  match value with
  | .error msg => msg
  | .ok text => text

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, mode, n] =>
    let initial := if mode = 0 then "" else "guard-"
    return s!"{appendTwoDigits initial n.toNat}|{appendFourDigits initial n.toNat}"
  | [1, mode, year,month,day,hour,minute,second,zone] =>
    let initial := if mode = 0 then "" else "guard-"
    let t : LocalTime := ⟨year,month.toNat,day.toNat,hour.toNat,minute.toNat,second.toNat,zone⟩
    return s!"{if outsideUTCRange t then 1 else 0}|{appendTimeCommon initial t}|{describe (appendUTCTime initial t)}|{describe (appendGeneralizedTime initial t)}"
  | _ => throw (IO.userError "incomplete ASN.1 time profile")
