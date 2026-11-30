import GoLean.Runtime.PointerStrings
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.PointerStrings

private def bytes (xs : List Nat) : String := String.intercalate "," (xs.map toString)

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: present :: explicit :: length :: raw =>
    let data := raw.map Int.toNat
    let p := if present == 0 then none else some data
    let (nocopy, aliases) := gostringnocopy p
    let payload := (gobytes data length).map bytes |>.getD "negative"
    return s!"{findnull p}|{bytes (gostring p)}|{bytes (internal_syscall_gostring p)}|{aliases}:{bytes nocopy}|{bytes (gostringn data explicit.toNat)}|{payload}"
  | 1 :: present :: raw =>
    let wide := raw.map Int.toNat
    let p := if present == 0 then none else some wide
    return s!"{findnullw p}|{bytes (gostringw wide)}"
  | _ => throw (IO.userError "invalid runtime pointer string fixture")
