import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.InternalUnmarshalDecode

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [valid, legacy, last, custom, source] := row
    | throw (IO.userError "expected five decoder fields")
  let eof := source == 0
  let trailing := source == 2
  let lookahead := if eof then some "eof"
    else if trailing && last == 1 then some "syntax" else none
  let decode (useCustom : Bool) (prior : Int × Nat × Bool) :=
    if eof then (prior, some "eof")
    else
      let length := if source == 3 then 7 else 1
      if useCustom then ((42, length, true), none)
      else if source == 3 then ((prior.1, length, false), some "type")
      else ((7, length, false), none)
  let ((value, offset, called), status) := internalUnmarshalDecode
    (valid == 1) (legacy == 1) (last == 1) ((19 : Int), (0 : Nat), false)
    lookahead (decode false) (if custom == 1 then some (decode true) else none)
    (if trailing then some "syntax" else none)
  return s!"{value}|{offset}|{called}|{status.getD "ok"}"
