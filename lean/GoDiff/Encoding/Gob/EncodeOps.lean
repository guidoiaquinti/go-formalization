import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.EncodeOps

open GoLean.Encoding.Gob

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let send :: start :: hasInstr :: field :: b :: i :: u :: real :: imag :: raw := row |
    throw (IO.userError "incomplete encoder operation profile")
  let s : EncodeCursor := ⟨[9],start,send == 1⟩
  let target := if hasInstr == 1 then some field else none
  let r := BitVec.ofNat 64 real.toNat
  let j := BitVec.ofNat 64 imag.toNat
  let bytes := raw.map Int.toNat
  let states := [encBool s target (b != 0), encInt s target i, encUint s target u.toNat,
    encFloat s target r, encComplex s target r j, encUint8Array s target bytes,
    encString s target bytes, encStructTerminator s]
  return String.intercalate "|" (states.map fun v => s!"{v.fieldnum}:{hex v.bytes}")
