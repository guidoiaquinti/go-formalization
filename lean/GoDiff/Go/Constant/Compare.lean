import GoLean.Go.Constant.Compare
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def operand (tag n d im di : Int) (raw : List Int) : ComparableConstant :=
  match tag with
  | 0 => .unknown
  | 1 => .boolean (n != 0)
  | 2 => .bytes (raw.map Int.toNat)
  | 6 => .complex ⟨n, d.toNat⟩ ⟨im, di.toNat⟩
  | _ => .real ⟨n, d.toNat⟩

def main : IO Unit := runTuple fun row => do
  let op :: x :: xn :: xd :: xi :: xdi :: y :: yn :: yd :: yi :: ydi :: count :: raw := row |
    throw (IO.userError "expected constant comparison metadata")
  let cmp : Comparison := match op with
    | 0 => .eq | 1 => .ne | 2 => .lt | 3 => .le | 4 => .gt | _ => .ge
  let a := operand x xn xd xi xdi (raw.take count.toNat)
  let b := operand y yn yd yi ydi (raw.drop count.toNat)
  return (compareConstant a cmp b).map toString |>.getD "invalid"
