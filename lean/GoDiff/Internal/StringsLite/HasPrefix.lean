import GoLean.Strings.CutPrefix
import GoLean.Strings.CutSuffix
import GoLean.Strings.Substring
import GoLean.Strings.ByteSearch
import GoLean.Strings.Clone
import GoDiff.Math.Bits.Tuple

private def encodeBytes (bytes : List (BitVec 8)) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList ('x' :: bytes.flatMap fun byte =>
    [digits[byte.toNat / 16]!, digits[byte.toNat % 16]!])

def main : IO Unit := runTuple fun fields => do
  let mode :: length :: words := fields | throw (IO.userError "expected the mode, affix length and bytes")
  if length < 0 || words.length < length.toNat then
    throw (IO.userError "invalid affix length")
  let bytes ← words.mapM (wordInput 8)
  let text := bytes.drop length.toNat
  let affix := bytes.take length.toNat
  match mode with
  | 0 => return toString (GoLean.Strings.hasPrefix text affix)
  | 1 => return toString (GoLean.Strings.hasSuffix text affix)
  | 2 => return encodeBytes (GoLean.Strings.trimPrefix text affix)
  | 3 => return encodeBytes (GoLean.Strings.trimSuffix text affix)
  | 4 =>
    let (result, matched) := GoLean.Strings.cutPrefix text affix
    return s!"{matched}:{encodeBytes result}"
  | 5 =>
    let (result, matched) := GoLean.Strings.cutSuffix text affix
    return s!"{matched}:{encodeBytes result}"
  | 6 =>
    return (GoLean.Strings.index (text.map BitVec.toNat) (affix.map BitVec.toNat)).elim "-1" toString
  | 7 =>
    let (before, after, found) := GoLean.Strings.cut (text.map BitVec.toNat) (affix.map BitVec.toNat)
    return s!"{found}:{encodeBytes (before.map (BitVec.ofNat 8))}:{encodeBytes (after.map (BitVec.ofNat 8))}"
  | 8 =>
    let [key] := affix | throw (IO.userError "expected one byte")
    return (GoLean.Strings.indexByte (text.map fun b => b.toNat.toUInt8) key.toNat.toUInt8).elim "-1" toString
  | 9 =>
    let (result, fresh) := GoLean.Strings.clone text
    return s!"{fresh}:{encodeBytes result}"
  | _ => throw (IO.userError "invalid affix mode")
