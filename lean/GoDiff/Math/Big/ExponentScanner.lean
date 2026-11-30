import GoLean.Math.Big.ExponentScanner
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.ExponentScanner

def main : IO Unit := runTuple fun row => do
  let rune :: binary :: separators :: fault :: refuseUnread :: raw := row
    | throw (IO.userError "expected exponent scanner fixture")
  let faultAt := if fault < 0 then none else some fault.toNat
  let stream : Stream := {input := (raw.map Int.toNat).toArray, faultAt, failUnread := refuseUnread != 0}
  let r := scanExponent stream (binary != 0) (separators != 0)
  return s!"{r.exponent}:{r.base}:{r.error}:{r.position}:{r.reads}:{r.unreads}|{ratTok rune}"
