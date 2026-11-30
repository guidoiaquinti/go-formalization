import GoLean.Go.Types.WriterBytes
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.WriterBytes

private def describe (r : WriteResult) : String :=
  let showBytes := fun xs : Bytes => String.intercalate "," (xs.map toString)
  match r with
  | .written xs => "bytes:" ++ showBytes xs
  | .missingBuffer => "buffer:"
  | .hashPanic msg => "hash:" ++ showBytes msg

private def constructor (w : Writer) : String :=
  s!"{w.buffer.getD 0}:{w.qualifier.getD 0}:{w.context.getD 0}:{w.seen.isEmpty}:{w.typeParams.isNone}:{w.paramNames}:{w.tpSubscripts}:{w.pkgInfo}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [0,b,q] => return constructor (newTypeWriter (if b == 0 then none else some b.toNat) (if q == 0 then none else some q.toNat))
  | [1,b,c] => return ((newTypeHasher (if b == 0 then none else some b.toNat) (if c == 0 then none else some c.toNat)).map constructor).getD "assertion"
  | [5,x] => return toString (ndigits x)
  | op :: mode :: length :: values =>
    let bytes := values.map fun n => n.toNat.toUInt8
    let buffer := if length < 0 then none else some (bytes.take length.toNat)
    let input := bytes.drop length.toNat
    match op with
    | 2 =>
      let [byte] := input | throw (IO.userError "invalid byte")
      return describe (writerByte buffer (mode != 0) byte)
    | 3 => return describe (writerString buffer input)
    | 4 => return describe (writerError buffer (mode != 0) input)
    | _ => throw (IO.userError "invalid operation")
  | _ => throw (IO.userError "invalid writer row")
