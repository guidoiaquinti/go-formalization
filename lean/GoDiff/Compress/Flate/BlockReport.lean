import GoLean.Compress.Flate.BlockWriter

namespace GoDiff.Compress.Flate.BlockReport

open GoLean.Compress.Flate
open BlockWriter

private def fnv : UInt64 := 14695981039346656037

def digestWords (values : List Nat) (start : UInt64 := fnv) : UInt64 :=
  values.foldl (fun h n => 1099511628211*h ^^^ n.toUInt64) start

private def encoder (enc : HuffmanGeneration.Encoder) : String :=
  toString (digestWords ((enc.codes.toList.map BitVec.toNat) ++ enc.bitCount.toList ++
    (enc.frequencyCache.toList.map fun k => k.literal*65536+k.frequency)))

def receipt (s : State) : String :=
  let w := s.core
  let writes := w.writes.foldl (fun a bytes => digestWords bytes.toList (digestWords [bytes.size] a)) fnv
  String.intercalate "|" [
    s!"{w.error}:{w.bits.toNat}:{w.nbits.toNat}:{w.nbytes}:{w.previous}:{s.wroteHuffman}",
    s!"{w.writes.length}:{writes}:{digestWords w.buffer.toList}",encoder s.literal,encoder s.temporary,
    encoder s.distance,encoder s.codegen,
    toString (digestWords (s.literalFreq.map UInt16.toNat ++ s.distanceFreq.map UInt16.toNat ++
      s.codegenFreq ++ s.codegenBytes))]

def byteAt (seed pattern i : Nat) : Nat :=
  match pattern with
  | 0 => seed%256
  | 1 => (seed+i)%256
  | 2 => (seed+i%4)%256
  | _ => ((seed+i*199) ^^^ (i/13*77+i/251*173))%256

end GoDiff.Compress.Flate.BlockReport
