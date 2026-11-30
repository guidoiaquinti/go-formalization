import GoLean.Crypto.Internal.Fips140Deps.ByteOrder
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.Fips140Deps.ByteOrder
open GoLean.Encoding.Binary (AppendWordResult)

private def bytesWire (input : List (BitVec 8)) : String :=
  String.intercalate "," (input.map fun b => toString b.toNat)

def main : IO Unit := runTuple fun row => do
  let raw :: offset :: size :: rest := row
    | throw (IO.userError "expected byte order fixture")
  let storage ← rest.mapM (wordInput 8)
  let backing := storage.drop offset.toNat
  let before := storage.take offset.toNat
  let input := backing.take size.toNat
  let word ← wordInput 64 raw
  let read (r : Option Nat) := r.map toString |>.getD "bounds"
  let put (r : Bool × List (BitVec 8)) :=
    s!"{r.1}:{bytesWire (before ++ r.2 ++ backing.drop size.toNat)}"
  let app (r : AppendWordResult) :=
    s!"{r.reused}:{bytesWire r.output}:{bytesWire (before ++ r.originalBacking)}"
  return String.intercalate "|" [
    read (leUint16 input), read (beUint32 input), read (beUint64 input), read (leUint64 input),
    put (bePutUint16 (word.truncate 16) input), put (bePutUint32 (word.truncate 32) input),
    put (bePutUint64 word input), put (lePutUint16 (word.truncate 16) input), put (lePutUint64 word input),
    app (beAppendUint16 (word.truncate 16) size.toNat backing),
    app (beAppendUint32 (word.truncate 32) size.toNat backing),
    app (beAppendUint64 word size.toNat backing)]
