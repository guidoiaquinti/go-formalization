import GoLean.Math.Big.IntMagnitude
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.IntMagnitude

private def showBytes (b : Bytes) : String :=
  let hex := "0123456789abcdef".toList.toArray
  String.ofList (b.flatMap fun v => [hex[v.toNat/16]!, hex[v.toNat%16]!])

def main : IO Unit := runTuple fun row => do
  let wordBits :: count :: wordsCount :: raw := row | throw (IO.userError "expected word and byte magnitudes")
  let words := setBits ((raw.take wordsCount.toNat).map Int.toNat)
  let b ← (raw.drop wordsCount.toNat).mapM (wordInput 8)
  let n := wordsMagnitude wordBits.toNat words
  let (fits, filled) := fillBytes n count.toNat
  return String.intercalate "|" [
    String.intercalate "," ((bits words).map toString), toString n,
    toString (setBytes b), showBytes (bytes n), s!"{fits}:{showBytes filled}"]
