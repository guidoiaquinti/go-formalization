import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Bzip2.MTFDecode

open GoLean.Compress.Bzip2

def main : IO Unit := runTuple fun row => do
  let index :: nilSlice :: raw := row | throw (IO.userError "expected index and symbols")
  let symbols ← raw.mapM fun value => do
    let byte ← wordInput 8 value
    return byte.toNat.toUInt8
  let decoded := match mtfDecode symbols index with
    | none => "panic"
    | some (value, updated) => String.intercalate " " (toString value :: updated.map toString)
  let first := (mtfFirst symbols).map toString |>.getD "panic"
  let constructor := match newMTFDecoder (if nilSlice == 1 then none else some symbols) with
    | none => "panic"
    | some none => "nil"
    | some (some values) => String.intercalate "," (values.map toString)
  let initialized := (newMTFDecoderWithRange index).map
    (fun values => String.intercalate "," (values.map toString)) |>.getD "panic"
  return String.intercalate "|" [decoded, first, constructor, initialized]
