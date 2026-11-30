import GoLean.Time.FormatText
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def bytes (s : List Nat) := String.intercalate "," (s.map toString)

def main : IO Unit := runTuple fun row => do
  let number :: count :: aLen :: bLen :: cLen :: raw := row |
    throw (IO.userError "expected lookup-table dimensions and input")
  let raw := raw.map Int.toNat
  let a := raw.take aLen.toNat
  let b := (raw.drop aLen.toNat).take bLen.toNat
  let c := (raw.drop (aLen+bLen).toNat).take cLen.toNat
  let value := raw.drop (aLen+bLen+cLen).toNat
  let (idx, suffix) := lookupFormatText value ([a,b,c].take count.toNat) 0
  let (ok, rest) := skipFormatText value a
  let matched := (matchFormatText value a).map toString |>.getD "panic"
  return s!"{startsWithLowerCase value}|{matched}|{idx}:{bytes suffix}|{ok}:{bytes rest}|{monthName number}|{weekdayName number}"
