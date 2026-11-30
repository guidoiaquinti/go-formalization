import GoLean.Encoding.Binary.VarintPut

namespace GoLean.Index.Suffixarray

open GoLean.Encoding.Binary (putVarint uvarintBytes)

private def packed (available : Nat) : List Nat → List (BitVec 8) × List Nat
  | [] => ([],[])
  | x :: rest =>
    if available < 10 then ([],x :: rest)
    else
      let value := uvarintBytes x
      let (tail,remaining) := packed (available-value.length) rest
      (value ++ tail,remaining)

private def header (carry : List (BitVec 8)) (n : Nat) : List (BitVec 8) :=
  (putVarint (BitVec.ofNat 64 n) 10 carry).2

private def emit : Nat → List (BitVec 8) → List Nat → List (List (BitVec 8))
  | 0, _, _ | _, _, [] => []
  | fuel+1, carry, offsets =>
    let (body,rest) := packed (16384-10) offsets
    let next := header carry (10+body.length)
    (next ++ body) :: emit fuel next rest

structure WriteTrace where
  failed : Bool
  offered : List (List (BitVec 8))

/-- Go 1.27.0 index/suffixarray/suffixarray.go:213–235. The
    data and offsets are those of a constructed valid suffix index. -/
def indexWrite (data : List (BitVec 8)) (offsets : List Nat) (failureCall : Nat) : WriteTrace :=
  let first := header (List.replicate 10 0) data.length
  let offers := first :: data :: emit offsets.length first offsets
  if failureCall > 0 && failureCall ≤ offers.length then ⟨true,offers.take failureCall⟩
  else ⟨false,offers⟩

theorem indexWrite_empty :
    (indexWrite [] [] 0).offered = [List.replicate 10 0,[]] := by
  simp [indexWrite, header, putVarint, GoLean.Encoding.Binary.signedVarintWord, uvarintBytes, emit]
  rfl

end GoLean.Index.Suffixarray
