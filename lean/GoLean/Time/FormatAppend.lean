import GoLean.Time.FractionComponents

namespace GoLean.Time

structure ByteAppend where
  visible : List Nat
  backing : List Nat
  shared : Bool
deriving DecidableEq

private def appendChunk (s : ByteAppend) (chunk : List Nat) : ByteAppend :=
  let kept := s.shared && s.visible.length + chunk.length ≤ s.backing.length
  let backing := if kept then
      s.visible ++ chunk ++ s.backing.drop (s.visible.length + chunk.length)
    else s.backing
  ⟨s.visible ++ chunk, backing, kept⟩

private def zeros : Nat → ByteAppend → ByteAppend
  | 0, s => s
  | n+1, s => zeros n (appendChunk s [48])

private def decimal (n : Nat) : List Nat := (toString n).toList.map Char.toNat

def appendInteger (s : ByteAppend) (x : Int) (width : Nat) : ByteAppend :=
  let signed := if x < 0 then appendChunk s [45] else s
  let digits := decimal x.natAbs
  let pad := width - digits.length
  if (width == 2 || width == 4) && digits.length ≤ width then
    appendChunk signed (List.replicate pad 48 ++ digits)
  else appendChunk (zeros pad signed) digits

def appendNanoseconds (s : ByteAppend) (nanos : Nat) (format : BitVec width) : ByteAppend :=
  let trim := format.toNat % 65536 == 35
  let count := fractionDigits format
  if trim && (count == 0 || nanos == 0) then s
  else
    let separator := fractionSeparator format
    let result := appendInteger (appendChunk s [separator]) (Int.ofNat nanos) 9
    let digits := (result.visible.drop (s.visible.length + 1)).take count
    let digits := if trim then (digits.reverse.dropWhile (· == 48)).reverse else digits
    let visible := if trim && digits.isEmpty then s.visible else s.visible ++ [separator] ++ digits
    {result with visible := visible}

theorem appendInteger_twoDigitGrowth :
    appendInteger ⟨[], [99], true⟩ 7 2 = ⟨[48, 55], [99], false⟩ := by decide

theorem appendNanoseconds_zeroTrim (s : ByteAppend) :
    appendNanoseconds s 0 (65571 : BitVec 64) = s := rfl

end GoLean.Time
