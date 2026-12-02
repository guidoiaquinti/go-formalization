import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.NewCBCGenericDecrypter

open GoLean.Crypto.Cipher

private def outcome (value : Int) : Option Int :=
  if value = -2 then none else some value

private def fixtureIV (kind : Int) (firstByte : BitVec 8) : Option (List (BitVec 8)) :=
  if kind = 0 then none else if kind = 1 then some [] else some [firstByte, 22]

private def renderState (state : CBCInit) : String :=
  let stored := state.iv.map (fun (values : List (BitVec 8)) =>
    String.intercalate "," (values.map (fun b => toString (BitVec.toNat b)))) |>.getD "-"
  s!"ok:{state.blockSize}:{stored}:{state.scratch.length}"

private def renderFailure (failure : CBCInitFailure) (offset : Nat) : String :=
  match failure with
  | .blockSize call => s!"panic{call + offset}"
  | .allocation => "allocation"

def main : IO Unit := runTuple fun row => do
  match row with
  | [kind, first, second] =>
    let (result, calls) := newCBC (outcome first) (outcome second) (fixtureIV kind 21)
    let status := match result with
      | .error reason => renderFailure reason 0
      | .ok state => renderState state
    return s!"{status}|{calls}"
  | [mode, kind, validation, cached, scratch] =>
    let constructor := if mode = 0 then newCBCGenericEncrypter else newCBCGenericDecrypter
    let (result, calls) := constructor (outcome validation) (outcome cached)
      (outcome scratch) (fixtureIV kind 31)
    let status := match result with
      | .error .validationPanic => "panic1"
      | .error .invalidIV => "invalidIV"
      | .error (.constructor cause) => renderFailure cause 1
      | .ok state => renderState state
    return s!"{status}|{calls}"
  | _ => throw (IO.userError "expected constructor fixture")
