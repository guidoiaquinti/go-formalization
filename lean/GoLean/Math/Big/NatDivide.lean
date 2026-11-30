import GoLean.Math.Big.NatShiftGrow

namespace GoLean.Math.Big.NatDivide

open NatShiftGrow (pack unpack)

private def write (dst : NatStorage width) (length value : Nat) : NatStorageResult width :=
  let z := natSet dst (unpack width length value)
  { z with slice := (natNorm z.slice).slice }

private def empty (dst : NatStorage width) : NatStorageResult width :=
  ⟨{ dst with length := 0 }, true⟩

-- Go 1.27.0 math/big/natdiv.go:597–638. Operands and work destinations
-- are disjoint. Model division after normalizing the top divisor word,
-- then denormalize the remainder in its full written window.
def divLarge (q r : NatStorage width) (u v : List (BitVec width)) :
    NatStorageResult width × NatStorageResult width :=
  let shift := width - 1 - (v.getLast?.getD 0).toNat.log2
  let scale := 2 ^ shift
  let scaledU := pack width u * scale
  let scaledV := pack width v * scale
  (write q (u.length - v.length + 1) (scaledU / scaledV),
   write r (u.length + 1) ((scaledU % scaledV) / scale))

-- math/big/natdiv.go:518–546. The single-word branch receives a scalar
-- remainder; a multiword divisor exceeding the dividend needs no quotient writes.
def divide (q r : NatStorage width) (u v : List (BitVec width)) :
    NatStorageResult width × NatStorageResult width :=
  let dividend := pack width u
  let divisor := pack width v
  if v.length == 1 then
    (write q u.length (dividend / divisor), natSetWord r (BitVec.ofNat width (dividend % divisor)))
  else if dividend < divisor then (empty q, natSet r u)
  else divLarge q r u v

theorem shortRemainderZero :
    (divide (⟨[7,9],1,false⟩ : NatStorage 8) ⟨[11],1,false⟩ [6] [3]).2 =
      ⟨⟨[11],0,false⟩,true⟩ := rfl

theorem largeCarryWindow :
    divLarge (⟨[],0,true⟩ : NatStorage 8) ⟨[91,92,93,94],1,false⟩ [3,2] [1,1] =
      (⟨⟨[2],1,false⟩,false⟩,⟨⟨[1,0,0,94],1,false⟩,true⟩) := rfl

end GoLean.Math.Big.NatDivide
