import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.EncodeEntry

open GoLean.Encoding.Gob

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let op :: kind :: number :: prior :: failure :: data := row |
    throw (IO.userError "incomplete encoder entry profile")
  if op == 0 then
    let r := encoderWriteMessage (data.map Int.toNat) prior.toNat failure.toNat
    return s!"{hex r.attempted}:{r.nextBuffer.length}:{r.firstError}"
  else
    let value := match kind with
      | 0 => EntryScalar.signed number
      | 1 => .unsigned number.toNat
      | _ => .boolean (number != 0)
    let encode := if op == 1 then encoderEncode else encoderEncodeValue
    let (invalid, depth) := encode none prior.toNat 0 2
    let (first, depth) := encode (some value) invalid.firstError failure.toNat depth
    let (next, depth) := encode (some (.signed (-909))) first.firstError 0 depth
    return s!"{invalid.firstError}|{hex first.attempted}:{first.firstError}|{hex next.attempted}:{next.firstError}:{depth}"
