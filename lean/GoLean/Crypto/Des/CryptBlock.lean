import GoLean.Crypto.Des.Feistel
import GoLean.Crypto.Des.PermuteBlock

namespace GoLean.Crypto.Des

def pairedRounds (box : Nat → Nat → BitVec 32) (left right : BitVec 32) :
    List (BitVec 64) → BitVec 32 × BitVec 32
  | k0 :: k1 :: rest =>
    let (l, r) := feistel box left right k0 k1
    pairedRounds box l r rest
  | _ => (left, right)

def initialHalves (word : BitVec 64) : BitVec 32 × BitVec 32 :=
  let initial := permuteInitialBlock word
  let l := (initial >>> 32).setWidth 32
  let r := initial.setWidth 32
  ((l <<< 1) ||| (l >>> 31), (r <<< 1) ||| (r >>> 31))

def finalWord (l r : BitVec 32) : BitVec 64 :=
  let l := (l <<< 31) ||| (l >>> 1)
  let r := (r <<< 31) ||| (r >>> 1)
  permuteFinalBlock ((r.setWidth 64 <<< 32) ||| l.setWidth 64)

/-- Go 1.27.0 crypto/des/block.go:12–36. The caller supplies one
big-endian source word, sixteen round subkeys and the initialized table. -/
def cryptBlock (box : Nat → Nat → BitVec 32) (word : BitVec 64)
    (subkeys : List (BitVec 64)) (decrypt : Bool) : BitVec 64 :=
  let (l, r) := initialHalves word
  let keys := subkeys.take 16
  let (l, r) := pairedRounds box l r (if decrypt then keys.reverse else keys)
  finalWord l r

theorem cryptBlock_decrypt_reverses (box : Nat → Nat → BitVec 32) (word : BitVec 64)
    (subkeys : List (BitVec 64)) (h : subkeys.length = 16) :
    cryptBlock box word subkeys true = cryptBlock box word subkeys.reverse false := by
  have whole : subkeys.take 16 = subkeys := by rw [← h, List.take_length]
  have h' : subkeys.reverse.length = 16 := by simpa using h
  have reversed : subkeys.reverse.take 16 = subkeys.reverse := by
    rw [← h', List.take_length]
  simp [cryptBlock, whole, reversed]

end GoLean.Crypto.Des
