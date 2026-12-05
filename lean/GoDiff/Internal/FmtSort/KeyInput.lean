import GoLean.Internal.FmtSort.Compare

namespace GoDiff.FmtSort

open GoLean.Internal.FmtSort

def key (kind : Int) (first second : Int) : Key :=
  let word := BitVec.ofInt 64 first
  let asFloat := fun i => Float.ofBits (UInt64.ofBitVec (BitVec.ofInt 64 i))
  match kind with
  | 0 => .signed word.toInt
  | 1 => .unsigned word.toNat
  | 2 => .floating (asFloat first)
  | 3 => .complex (asFloat first) (asFloat second)
  | 4 => .boolean (first != 0)
  | 5 => .bytes ((List.range 8).reverse.map fun i => Int.ofNat ((word.toNat >>> (8*i)) % 256))
  | 6 => .arrayPair word.toInt (BitVec.ofInt 64 second).toInt
  | _ => .structPair word.toInt (BitVec.ofInt 64 second).toInt

end GoDiff.FmtSort
