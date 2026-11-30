import GoLean.Runtime.GCBitAddress
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.GCBitAddress

def main : IO Unit := runTuple fun row => do
  let index :: which :: free :: scan :: contents := row
    | throw (IO.userError "invalid GC bit address fixture")
  let i := index.toNat.toUInt64
  let whichByte := which.toNat.toUInt16
  let bytes := contents.toArray.map (fun b => b.toNat.toUInt8)
  let read (n : Nat) := bytes[n]?.getD 0
  let p := bitp 0 i
  let (allocation, storedIndex) := allocBitsForIndex 0 i
  let cache := refillAllocCache read whichByte
  let free := isFree read free.toNat.toUInt16 i
  let newly := isFreeOrNewlyAllocated read scan.toNat.toUInt16 i
  return s!"{bytep 0 whichByte.toNat.toUInt64} {p.address} {p.mask} {allocation.address} {allocation.mask} {storedIndex} {cache} {free} {newly}"
