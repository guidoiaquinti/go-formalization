import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Adler32.Binary

open GoLean.Hash.Adler32

private def bytes (data : List UInt8) : String :=
  String.intercalate "," (data.map fun value => toString value.toNat)

private def slice (result : SliceResult) : String :=
  let reused := if result.reused then "1" else "0"
  s!"{result.bytes.elim "panic" bytes}:{bytes result.backing}:{reused}"

private def parsed : Except StateError UInt32 → String
  | .error .identifier => "identifier"
  | .error .length => "length"
  | .error .panic => "panic"
  | .ok word => toString word.toNat

def main : IO Unit := runTuple fun row => do
  let present :: word :: len :: capacity :: raw := row |
    throw (IO.userError "expected receiver, word, slice length, and capacity")
  let bits ← wordInput 32 word
  let state := if present == 0 then none else some bits.toNat.toUInt32
  let all ← raw.mapM (fun byte => return (← wordInput 8 byte).toNat.toUInt8)
  let backing := all.take capacity.toNat
  let frame := all.drop capacity.toNat
  let store := state.toList
  let source := state.map (fun _ => 0)
  let read (words : List UInt32) (index : Nat) :=
    words[index]?.elim "absent" (fun x => toString x.toNat)
  let cloned := (clone store source).elim "panic" fun (location, words) =>
    s!"{read words location}:{location != 0}:{read (words.set location 0) 0}"
  let (first, withFirst) := new []
  let (second, withBoth) := new withFirst
  let initial := s!"{read withBoth first}:{read withBoth second}:{first != second}:{read (withBoth.set first 0) second}"
  return String.intercalate ";" [
    slice (appendBinary state len.toNat backing), (marshalBinary state).elim "panic" bytes,
    parsed (unmarshalBinary state frame), slice (sum state len.toNat backing), cloned, initial]
