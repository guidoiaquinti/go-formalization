import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Crc64.Binary

open GoLean.Hash.Crc64

/-- Expand a compact case ID into 256 deterministic words. The Go fixture
uses the same word generator, then independently computes the table CRC. -/
private def generatedWord (seed : UInt64) (index : Fin 256) : BitVec 64 :=
  let word := seed + (UInt64.ofNat index.val + 1) * 0x9e3779b97f4a7c15
  let word := (word ^^^ (word >>> 30)) * 0xbf58476d1ce4e5b9
  let word := (word ^^^ (word >>> 27)) * 0x94d049bb133111eb
  (word ^^^ (word >>> 31)).toBitVec

def main : IO Unit := do
  let hashes := #[tableSum none, tableSum (some (makeTable iso)),
    tableSum (some (makeTable ecma)), tableSum (some (fun _ => 0))]
  runTuple fun row => do
    match row with
    | 0 :: words =>
      let words ← words.mapM (wordInput 64)
      if words.length != 256 then throw (IO.userError "expected table of 256 words")
      return toString (tableSum (some (fun i => words[i.val]?.getD 0))).toNat
    | [2, seed] =>
      let seed ← wordInput 64 seed
      return toString (tableSum (some (generatedWord (UInt64.ofNat seed.toNat)))).toNat
    | 1 :: selector :: crc :: initialLength :: bytes =>
      let some hash := hashes[selector.toNat]? | throw (IO.userError "unknown table selector")
      let crc ← wordInput 64 crc
      let bytes ← bytes.mapM (wordInput 8)
      let (appended, appendError) := appendBinary crc hash (bytes.take initialLength.toNat)
      let (marshaled, marshalError) := marshalBinary crc hash
      let (code, state) := unmarshalBinary crc hash (bytes.drop initialLength.toNat)
      let render (values : List (BitVec 8)) := String.intercalate " " (values.map fun b => toString b.toNat)
      return s!"{hash.toNat} {appendError} {render appended} / {marshalError} {render marshaled} / {code} {state.toNat}"
    | _ => throw (IO.userError "expected table or binary case")
