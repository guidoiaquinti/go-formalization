import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.SendTypes

open GoLean.Encoding.Gob

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let op :: id :: described :: rejects :: raw := row |
    throw (IO.userError "incomplete type sender profile")
  let children := raw.map Int.toNat
  let send (known reject : Bool) :=
    if op == 0 then encoderSendActualType id.toNat children known reject
    else if op == 1 then encoderSendType id.toNat children (described == 1) known reject
    else encoderSendTypeDescriptor id.toNat children (described == 1) known reject
  let describe (s : TypeSendResult) :=
    let attempted := String.intercalate "," (s.attempted.map toString)
    s!"{attempted}:{s.restored}:{s.failed}:{hex (encoderSendTypeId id.toNat s.restored [9])}"
  let first := send false (rejects == 1)
  let second := send first.restored false
  let third := send second.restored false
  return String.intercalate "|" [describe first, describe second, describe third]
