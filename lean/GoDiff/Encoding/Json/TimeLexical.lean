import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.TimeLexical

open GoLean.Encoding.Json.TimeLexical

private def octets (xs : List Nat) := String.intercalate "," (xs.map toString)

def main : IO Unit := runTuple fun row => do
  let [input, out] := (row.drop 8).splitOn (-2) |
    throw (IO.userError "expected time input and output prefix")
  let [sec, nsec, magnitude, digits, n, flags, target] := row.take 7 |
    throw (IO.userError "expected time input metadata")
  let input := input.map Int.toNat
  let out := out.map Int.toNat
  let (sign, mag) := mayAppendDurationSign out sec
  let applied := mayApplyDurationSign magnitude.toNat (flags.toNat % 2 == 1)
  let (s, ns) := negateSecNano sec nsec
  let (pv, pok) := parsePaddedBase10 input digits.toNat
  let (fv, fok) := parseFracBase10 input digits.toNat
  let (body, neg) := consumeSign input (flags.toNat / 2 % 2 == 1)
  let (before, after) := bytesCutByte input target.toNat (flags.toNat / 4 % 2 == 1)
  return String.intercalate "|" [
    octets sign, toString mag, toString applied, toString s, toString ns,
    octets (appendPaddedBase10 out n.toNat digits.toNat), octets (appendFracBase10 out n.toNat digits.toNat),
    s!"{pv}:{pok}", s!"{fv}:{fok}", s!"{octets body}:{neg}",
    octets before, after.map octets |>.getD "-", toString (parseDec2 input)]
