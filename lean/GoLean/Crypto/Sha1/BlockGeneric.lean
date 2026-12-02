import Std

namespace GoLean.Crypto.Sha1

structure ChainingWords where
  a : BitVec 32
  b : BitVec 32
  c : BitVec 32
  d : BitVec 32
  e : BitVec 32
  deriving DecidableEq

private def loadWord (bytes : Array (BitVec 8)) (offset : Nat) : BitVec 32 :=
  (bytes[offset]!.zeroExtend 32 <<< 24) ||| (bytes[offset+1]!.zeroExtend 32 <<< 16) |||
    (bytes[offset+2]!.zeroExtend 32 <<< 8) ||| bytes[offset+3]!.zeroExtend 32

private def step (state : ChainingWords × Array (BitVec 32)) (i : Nat) :
    ChainingWords × Array (BitVec 32) :=
  let (s, schedule) := state
  let slot := i % 16
  let schedule := if i < 16 then schedule else
    let word := schedule[(i-3) % 16]! ^^^ schedule[(i-8) % 16]! ^^^
      schedule[(i-14) % 16]! ^^^ schedule[slot]!
    schedule.set! slot (word.rotateLeft 1)
  let (mix, constant) :=
    if i < 20 then ((s.b &&& s.c) ||| (~~~s.b &&& s.d), 0x5a827999)
    else if i < 40 then (s.b ^^^ s.c ^^^ s.d, 0x6ed9eba1)
    else if i < 60 then (((s.b ||| s.c) &&& s.d) ||| (s.b &&& s.c), 0x8f1bbcdc)
    else (s.b ^^^ s.c ^^^ s.d, 0xca62c1d6)
  let next := s.a.rotateLeft 5 + mix + s.e + schedule[slot]! + constant
  (⟨next, s.a, s.b.rotateLeft 30, s.c, s.d⟩, schedule)

private def compress (bytes : Array (BitVec 8)) (s : ChainingWords) (block : Nat) :
    ChainingWords :=
  let schedule := (List.range 16).toArray.map (fun i => loadWord bytes (64*block + 4*i))
  let result := ((List.range 80).foldl step (s, schedule)).1
  ⟨s.a + result.a, s.b + result.b, s.c + result.c, s.d + result.d, s.e + result.e⟩

/-- Go 1.27.0 crypto/sha1/sha1block.go:20–83. Compresses the complete prefix
using the portable 16-word schedule. Only chaining words are modified. -/
def blockGeneric (state : ChainingWords) (bytes : List (BitVec 8)) : ChainingWords :=
  (List.range (bytes.length / 64)).foldl (compress bytes.toArray) state

theorem blockGeneric_short (state : ChainingWords) (bytes : List (BitVec 8))
    (h : bytes.length < 64) : blockGeneric state bytes = state := by
  simp [blockGeneric, Nat.div_eq_of_lt h]

set_option maxRecDepth 8192 in
set_option maxHeartbeats 1000000 in
theorem blockGeneric_paddedEmpty :
    blockGeneric ⟨0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0⟩
      ([128] ++ List.replicate 63 0) =
    ⟨0xda39a3ee, 0x5e6b4b0d, 0x3255bfef, 0x95601890, 0xafd80709⟩ := by
  decide +kernel

end GoLean.Crypto.Sha1
