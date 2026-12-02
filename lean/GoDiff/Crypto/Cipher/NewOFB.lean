import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.NewOFB

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let [fips, size, length] := row | throw (IO.userError "expected OFB profile")
  let iv := (List.range length.toNat).map (fun i => BitVec.ofNat 8 (i + 1))
  let (result, calls) := newOFB (fips = 1) (if size = -1 then none else some size) iv
  let status := match result with
    | .error .prohibited => "prohibited"
    | .error .callback => "callback"
    | .error .invalidIV => "invalid"
    | .ok state =>
      if state.feedback == iv && state.output.isEmpty && state.used == 0 then s!"ok:{state.capacity}"
      else "bad-state"
  return s!"{status}|{calls}"
