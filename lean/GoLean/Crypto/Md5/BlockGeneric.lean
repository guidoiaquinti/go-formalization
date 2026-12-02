import Std

namespace GoLean.Crypto.Md5

structure ChainingWords where
  a : BitVec 32
  b : BitVec 32
  c : BitVec 32
  d : BitVec 32
  deriving DecidableEq

private def constants : Array (BitVec 32) := #[
  0xd76aa478, 0xe8c7b756, 0x242070db, 0xc1bdceee, 0xf57c0faf, 0x4787c62a, 0xa8304613, 0xfd469501,
  0x698098d8, 0x8b44f7af, 0xffff5bb1, 0x895cd7be, 0x6b901122, 0xfd987193, 0xa679438e, 0x49b40821,
  0xf61e2562, 0xc040b340, 0x265e5a51, 0xe9b6c7aa, 0xd62f105d, 0x02441453, 0xd8a1e681, 0xe7d3fbc8,
  0x21e1cde6, 0xc33707d6, 0xf4d50d87, 0x455a14ed, 0xa9e3e905, 0xfcefa3f8, 0x676f02d9, 0x8d2a4c8a,
  0xfffa3942, 0x8771f681, 0x6d9d6122, 0xfde5380c, 0xa4beea44, 0x4bdecfa9, 0xf6bb4b60, 0xbebfbc70,
  0x289b7ec6, 0xeaa127fa, 0xd4ef3085, 0x04881d05, 0xd9d4d039, 0xe6db99e5, 0x1fa27cf8, 0xc4ac5665,
  0xf4292244, 0x432aff97, 0xab9423a7, 0xfc93a039, 0x655b59c3, 0x8f0ccc92, 0xffeff47d, 0x85845dd1,
  0x6fa87e4f, 0xfe2ce6e0, 0xa3014314, 0x4e0811a1, 0xf7537e82, 0xbd3af235, 0x2ad7d2bb, 0xeb86d391]

private def loadWord (bytes : Array (BitVec 8)) (offset : Nat) : BitVec 32 :=
  bytes[offset]!.zeroExtend 32 ||| (bytes[offset+1]!.zeroExtend 32 <<< 8) |||
    (bytes[offset+2]!.zeroExtend 32 <<< 16) ||| (bytes[offset+3]!.zeroExtend 32 <<< 24)

private def step (words : Array (BitVec 32)) (s : ChainingWords) (i : Nat) :
    ChainingWords :=
  let (mix, index, rotate) :=
    if i < 16 then (((s.c ^^^ s.d) &&& s.b) ^^^ s.d, i, (#[7, 12, 17, 22] : Array Nat)[i % 4]!)
    else if i < 32 then (((s.b ^^^ s.c) &&& s.d) ^^^ s.c, (5*i+1) % 16,
      (#[5, 9, 14, 20] : Array Nat)[i % 4]!)
    else if i < 48 then (s.b ^^^ s.c ^^^ s.d, (3*i+5) % 16, (#[4, 11, 16, 23] : Array Nat)[i % 4]!)
    else (s.c ^^^ (s.b ||| ~~~s.d), (7*i) % 16, (#[6, 10, 15, 21] : Array Nat)[i % 4]!)
  ⟨s.d, s.b + (mix + s.a + words[index]! + constants[i]!).rotateLeft rotate, s.b, s.c⟩

private def compress (bytes : Array (BitVec 8)) (s : ChainingWords) (block : Nat) :
    ChainingWords :=
  let input := (List.range 16).toArray.map (fun i => loadWord bytes (64*block + 4*i))
  let result := (List.range 64).foldl (step input) s
  ⟨s.a + result.a, s.b + result.b, s.c + result.c, s.d + result.d⟩

/-- Go 1.27.0 crypto/md5/md5block.go:14–125. The four rotating variables
are represented by permuting the state after each of the 64 unrolled updates.
Only complete blocks are loaded. Other receiver fields are untouched. -/
def blockGeneric (state : ChainingWords) (bytes : List (BitVec 8)) : ChainingWords :=
  (List.range (bytes.length / 64)).foldl (compress bytes.toArray) state

theorem blockGeneric_short (state : ChainingWords) (bytes : List (BitVec 8))
    (h : bytes.length < 64) : blockGeneric state bytes = state := by
  simp [blockGeneric, Nat.div_eq_of_lt h]

set_option maxRecDepth 8192 in
set_option maxHeartbeats 1000000 in
theorem blockGeneric_paddedEmpty :
    blockGeneric ⟨0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476⟩
      ([128] ++ List.replicate 63 0) = ⟨0xd98c1dd4, 0x04b2008f, 0x980980e9, 0x7e42f8ec⟩ := by
  decide +kernel

end GoLean.Crypto.Md5
