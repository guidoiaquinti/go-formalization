import GoLean.Crypto.Sha1.Sum

open GoLean.Crypto.Sha1

private def nibble (c : Char) : Option Nat :=
  if '0' ≤ c && c ≤ '9' then some (c.toNat - '0'.toNat)
  else if 'a' ≤ c && c ≤ 'f' then some (c.toNat - 'a'.toNat + 10)
  else none

private def parseHex : List Char → Option (List (BitVec 8))
  | [] => some []
  | a :: b :: rest => do
    let high ← nibble a
    let low ← nibble b
    let bytes ← parseHex rest
    return BitVec.ofNat 8 (16 * high + low) :: bytes
  | [_] => none

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let line ← stdin.getLine
    if line.isEmpty then break
    let some bytes := parseHex line.trimAscii.toString.toList
      | throw (IO.userError "expected lowercase hexadecimal bytes")
    stdout.putStrLn (String.intercalate "," ((sha1Sum bytes).map (fun b => toString b.toNat)))
