import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.TimeAppendMarshal

open GoLean.Encoding.Json

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

def main : IO Unit := runTuple fun row => do
  let [index, mode, hasPrefix] := row | throw (IO.userError "expected time formatting fixture")
  let normal := "2001-02-03T04:05:06"
  let token := match index with
    | 0 => "1969-12-31T23:59:59" ++ (if mode == 0 then ".999999999Z" else "Z")
    | 1 => normal ++ "+05:30"
    | 2 => normal ++ "+24:00"
    | 3 => normal ++ "-24:00"
    | 4 => normal ++ "+100:00"
    | _ => "10000-02-03T04:05:06Z"
  let layout : TimeMarshalLayout :=
    if mode < 2 then .rfc3339 (bytes token)
    else if mode == 2 then .custom (bytes (if index == 0 then "1969" else if index == 5 then "10000" else "2001"))
    else .unix (-1) 999999999 ((mode - 3).toNat * 3)
  let (result, status) := timeAppendMarshal (if hasPrefix == 1 then bytes "pre:" else []) layout
  let output := String.fromUTF8! ⟨(result.map UInt8.ofNat).toArray⟩
  return output ++ "|" ++ status
