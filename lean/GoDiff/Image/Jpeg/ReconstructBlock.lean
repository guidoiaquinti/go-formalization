import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.ReconstructBlock

open GoLean.Image.Jpeg

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let [plane,x,y,h,v,seed,pattern,q] := row
    | throw (IO.userError "expected JPEG reconstruction inputs")
  let block := ((List.range 64).map fun i =>
    BitVec.ofInt 32 (if pattern == 0 then 0
                    else if pattern == 1 then (if i == seed.toNat % 64 then seed-128 else 0)
                    else (seed*8191 + Int.ofNat (i*i*113 + i*991)) % 65536 - 32768)).toArray
  let quant := ((List.range 64).map fun i => BitVec.ofNat 32 (1 + (q.toNat+17*i) % 65535)).toArray
  let stride := 8 * (x.toNat+1) * h.toNat + 3 + plane.toNat
  let result := reconstructBlock block quant ⟨x.toNat,y.toNat,stride,h.toNat,v.toNat⟩
  let coeff := String.intercalate "," (result.coefficients.toList.map (fun v => toString v.toInt))
  return s!"{result.origin}|{result.width}|{hex result.pixels}|{coeff}"
