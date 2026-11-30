import GoLean.Math.Big.NatMul

namespace GoLean.Math.Big.NatBytes

open NatMul (words pack)

def encodeBE (n value : Nat) : List Nat :=
  (List.range n).map (fun i => value / 256^(n-1-i) % 256)

def decodeBE (bytes : List Nat) : Nat :=
  bytes.foldl (fun x b => 256*x+b) 0

/-- Go 1.27.0 math/big/nat.go:1063–1069. Only the first native word
    of a sufficiently long byte slice contributes. -/
def bigEndianWord (width : Nat) (bytes : List Nat) : Nat :=
  decodeBE (bytes.take (width/8))

structure ByteResult where
  contents : List Nat
  index : Option Nat

/-- Go 1.27.0 math/big/nat.go:1036–1061. The low bytes have already
    been written if the remaining high bytes fail to fit. -/
def natBytes (width : Nat) (x : List (BitVec width)) (buf : List Nat) : ByteResult :=
  let value := pack x
  let filled := min buf.length (x.length*(width/8))
  let start := buf.length-filled
  let suffix := encodeBE filled value
  let bytes := buf.take start ++ suffix
  if value >= 256^buf.length then ⟨bytes,none⟩
  else
    let count := (suffix.dropWhile (· == 0)).length
    ⟨bytes,some (buf.length-count)⟩

/-- Go 1.27.0 math/big/nat.go:1073–1093. Writing a zero-padded input
    still sizes the temporary window from the original byte count. -/
def natSetBytes (z : NatStorage width) (bytes : List Nat) : NatStorageResult width :=
  let whole := width/8
  let result := natSet z (words width ((bytes.length+whole-1)/whole) (decodeBE bytes))
  {result with slice := (natNorm result.slice).slice}

theorem bigEndianWord_prefix :
    bigEndianWord 32 [0,1,2,3,4] = 66051 := rfl

theorem natBytes_partial :
    natBytes 16 ([0x1234] : List (BitVec 16)) [9] = ⟨[0x34],none⟩ := rfl

theorem natSetBytes_padding :
    natSetBytes (⟨[77,88], 2, false⟩ : NatStorage 8) [0,3] =
      ⟨⟨[3,0], 1, false⟩, true⟩ := rfl

end GoLean.Math.Big.NatBytes
