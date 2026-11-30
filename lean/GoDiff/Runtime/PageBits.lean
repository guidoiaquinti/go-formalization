import GoLean.Runtime.PageBits
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.PageBits

private def words (b : Bitmap) : String := String.intercalate "," (b.map toString)

def main : IO Unit := runTuple fun row => do
  match row with
  | i :: n :: v :: raw =>
    let i := i.toNat
    let n := n.toNat
    let v := v.toNat.toUInt64
    let b := raw.map (·.toNat.toUInt64)
    return String.intercalate "|" ([toString (get b i), toString (block64 b i),
      toString (popcntRange b i n), toString (pages64 b i)] ++
      ([set b i, clear b i, setRange b i n, clearRange b i n, setAll b, clearAll b,
        setBlock64 b i v, clearBlock64 b i v, allocRange b i n, allocAll b,
        free1 b i, free b i n, freeAll b, allocPages64 b i v].map words))
  | _ => throw (IO.userError "invalid page bitmap fixture")
