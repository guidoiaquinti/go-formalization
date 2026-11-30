import GoLean.Encoding.Binary.EndianRead

namespace GoLean.Crypto.Internal.Fips140.Sha256

abbrev Bytes := List (BitVec 8)

structure Words where
  a : UInt32
  b : UInt32
  c : UInt32
  d : UInt32
  e : UInt32
  f : UInt32
  g : UInt32
  h : UInt32
  deriving Inhabited

def Words.toList (s : Words) : List UInt32 := [s.a,s.b,s.c,s.d,s.e,s.f,s.g,s.h]

def Words.fromList (input : List UInt32) : Words :=
  match input with
  | [a,b,c,d,e,f,g,h] => ⟨a,b,c,d,e,f,g,h⟩
  | _ => default

structure Digest where
  words : Words := default
  buffer : Bytes := List.replicate 64 0
  buffered : Nat := 0
  length : UInt64 := 0
  is224 : Bool := false

private def initial (is224 : Bool) : Words :=
  if is224 then ⟨0xc1059ed8,0x367cd507,0x3070dd17,0xf70e5939,
                 0xffc00b31,0x68581511,0x64f98fa7,0xbefa4fa4⟩
  else ⟨0x6a09e667,0xbb67ae85,0x3c6ef372,0xa54ff53a,
        0x510e527f,0x9b05688c,0x1f83d9ab,0x5be0cd19⟩

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:124. -/
def reset (d : Digest) : Digest :=
  { d with words := initial d.is224, buffered := 0, length := 0 }

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:149. -/
def new256 : Digest := reset {}

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:156. -/
def new224 : Digest := reset { is224 := true }

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:163. -/
def size (d : Digest) : Nat := if d.is224 then 28 else 32

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:170.
The ignored receiver also represents a nil pointer. -/
def blockSize (_ : Option Digest) : Nat := 64

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:119.
A value copy represents separate mutable Go storage. -/
def clone (d : Digest) : Digest := d

private def bigEndian (width : Nat) (value : Nat) : Bytes :=
  (List.range width).reverse.map fun i => BitVec.ofNat 8 (value / 256^i)

private def wordsBytes (words : Words) : Bytes :=
  words.toList.flatMap fun w => bigEndian 4 w.toNat

private def identifier (is224 : Bool) : Bytes := [115,104,97,if is224 then 2 else 3]

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:69. -/
def appendBinary (d : Digest) (pre : Bytes) : Bytes :=
  pre ++ identifier d.is224 ++ wordsBytes d.words ++ d.buffer.take d.buffered ++
    List.replicate (64-d.buffered) 0 ++ bigEndian 8 d.length.toNat

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:65. -/
def marshalBinary (d : Digest) : Bytes := appendBinary d []

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:115. -/
def consumeUint32 (input : Bytes) : Option (Bytes × UInt32) :=
  (Encoding.Binary.bigUint32 input).map fun n => (input.drop 4,n.toUInt32)

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:111. -/
def consumeUint64 (input : Bytes) : Option (Bytes × UInt64) :=
  (Encoding.Binary.bigUint64 input).map fun n => (input.drop 8,n.toUInt64)

inductive StateError where
  | identifier
  | size
  deriving DecidableEq

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:89. -/
def unmarshalBinary (d : Digest) (input : Bytes) : Except StateError Digest := do
  if input.take 4 != identifier d.is224 then throw .identifier
  if input.length != 108 then throw .size
  let (rest,words) := (List.range 8).foldl (fun (bytes,ws) _ =>
    let (tail,word) := (consumeUint32 bytes).getD ([],0)
    (tail,word :: ws)) (input.drop 4,[])
  let length := ((consumeUint64 (rest.drop 64)).getD ([],0)).2
  return { d with words := Words.fromList words.reverse, buffer := rest.take 64,
                  buffered := length.toNat % 64, length }

private def constants : Array UInt32 :=
  #[0x428a2f98,0x71374491,0xb5c0fbcf,0xe9b5dba5,0x3956c25b,0x59f111f1,0x923f82a4,0xab1c5ed5,
    0xd807aa98,0x12835b01,0x243185be,0x550c7dc3,0x72be5d74,0x80deb1fe,0x9bdc06a7,0xc19bf174,
    0xe49b69c1,0xefbe4786,0x0fc19dc6,0x240ca1cc,0x2de92c6f,0x4a7484aa,0x5cb0a9dc,0x76f988da,
    0x983e5152,0xa831c66d,0xb00327c8,0xbf597fc7,0xc6e00bf3,0xd5a79147,0x06ca6351,0x14292967,
    0x27b70a85,0x2e1b2138,0x4d2c6dfc,0x53380d13,0x650a7354,0x766a0abb,0x81c2c92e,0x92722c85,
    0xa2bfe8a1,0xa81a664b,0xc24b8b70,0xc76c51a3,0xd192e819,0xd6990624,0xf40e3585,0x106aa070,
    0x19a4c116,0x1e376c08,0x2748774c,0x34b0bcb5,0x391c0cb3,0x4ed8aa4a,0x5b9cca4f,0x682e6ff3,
    0x748f82ee,0x78a5636f,0x84c87814,0x8cc70208,0x90befffa,0xa4506ceb,0xbef9a3f7,0xc67178f2]

private def rotate (w : UInt32) (n : UInt32) : UInt32 := (w >>> n) ||| (w <<< (32-n))

private def oneBlock (start : Words) (data : Array (BitVec 8)) (offset : Nat) : Words := Id.run do
  let mut schedule := Array.replicate 64 (0 : UInt32)
  let mut s := start
  for i in [:64] do
    let w :=
      if i < 16 then
        let j := offset+4*i
        data[j]!.toNat.toUInt32 <<< 24 ||| data[j+1]!.toNat.toUInt32 <<< 16 |||
          data[j+2]!.toNat.toUInt32 <<< 8 ||| data[j+3]!.toNat.toUInt32
      else
        let x := schedule[i-2]!
        let y := schedule[i-15]!
        (rotate x 17 ^^^ rotate x 19 ^^^ (x >>> 10)) + schedule[i-7]! +
          (rotate y 7 ^^^ rotate y 18 ^^^ (y >>> 3)) + schedule[i-16]!
    schedule := schedule.set! i w
    let top := s.h + (rotate s.e 6 ^^^ rotate s.e 11 ^^^ rotate s.e 25) +
      ((s.e &&& s.f) ^^^ ((~~~s.e) &&& s.g)) + constants[i]! + w
    let bottom := (rotate s.a 2 ^^^ rotate s.a 13 ^^^ rotate s.a 22) +
      ((s.a &&& s.b) ^^^ (s.a &&& s.c) ^^^ (s.b &&& s.c))
    s := ⟨top+bottom,s.a,s.b,s.c,s.d+top,s.e,s.f,s.g⟩
  return ⟨start.a+s.a,start.b+s.b,start.c+s.c,start.d+s.d,
           start.e+s.e,start.f+s.f,start.g+s.g,start.h+s.h⟩

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256block.go:80.
Processes complete blocks and ignores a trailing partial block. -/
def blockGeneric (d : Digest) (input : Bytes) : Digest := Id.run do
  let data := input.toArray
  let mut words := d.words
  for i in [:data.size/64] do
    words := oneBlock words data (64*i)
  return { d with words }

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:172.
Complete block calls use the generic state transform. Platform-specific
dispatch and assembly implementation details are outside this model. -/
def write (d : Digest) (input : Bytes) : Digest :=
  let d := { d with length := d.length+input.length.toUInt64 }
  let (d,rest) :=
    if d.buffered == 0 then (d,input)
    else
      let copied := min (64-d.buffered) input.length
      let buffer := d.buffer.take d.buffered ++ input.take copied ++
        d.buffer.drop (d.buffered+copied)
      let n := d.buffered+copied
      let d := { d with buffer,buffered := n }
      (if n == 64 then blockGeneric { d with buffered := 0 } buffer else d,input.drop copied)
  let complete := rest.length/64*64
  let d := blockGeneric d (rest.take complete)
  let tail := rest.drop complete
  if tail.isEmpty then d
  else { d with buffer := tail ++ d.buffer.drop tail.length,buffered := tail.length }

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:211. Includes the
updated receiver and the zero-padded last word for SHA-224. -/
def checkSum (d : Digest) : Digest × Option Bytes :=
  let residue := d.length.toNat % 64
  let padding := 1 + (119-residue)%64
  let final := write d ((128 : BitVec 8) :: (List.replicate (padding-1) (0 : BitVec 8) ++ bigEndian 8 (d.length <<< 3).toNat))
  let bytes := wordsBytes final.words
  (final,if final.buffered != 0 then none
         else if d.is224 then some (bytes.take 28 ++ [0,0,0,0]) else some bytes)

/-- Go 1.27.0 crypto/internal/fips140/sha256/sha256.go:200.
Only the byte result is modeled. The approved counter is external. -/
def sum (d : Digest) (pre : Bytes) : Option Bytes :=
  (checkSum d).2.map fun digest => pre ++ digest.take (size d)

theorem reset_preservesBuffer (d : Digest) :
    (reset d).buffer = d.buffer ∧ (reset d).buffered = 0 ∧ (reset d).length = 0 :=
  ⟨rfl,rfl,rfl⟩

theorem new256_iv : new256.words.a = 0x6a09e667 ∧ new256.is224 = false := ⟨rfl,rfl⟩
theorem new224_iv : new224.words.a = 0xc1059ed8 ∧ new224.is224 = true := ⟨rfl,rfl⟩

theorem size_sha224 (d : Digest) (h : d.is224 = true) : size d = 28 := by
  simp [size,h]

theorem blockSize_nil : blockSize none = 64 := rfl

theorem clone_preservesState (d : Digest) : clone d = d := rfl

theorem appendBinary_prefix (d : Digest) (pre : Bytes) :
    (appendBinary d pre).take pre.length = pre := by
  simp [appendBinary, List.append_assoc]

theorem marshalBinary_header (d : Digest) :
    (marshalBinary d).take 4 = [115,104,97,if d.is224 then 2 else 3] := rfl

theorem consumeUint32_empty : consumeUint32 [] = none := rfl
theorem consumeUint64_empty : consumeUint64 [] = none := rfl

theorem unmarshalBinary_empty (d : Digest) : unmarshalBinary d [] = .error .identifier := rfl

theorem blockGeneric_empty (d : Digest) : blockGeneric d [] = d := by
  simp [blockGeneric]

theorem write_empty_unbuffered (d : Digest) (empty : d.buffered = 0) : write d [] = d := by
  simp [write, empty, blockGeneric_empty]
  cases d
  simp_all

theorem sum_empty_input_prefix (d : Digest) (pre : Bytes) (digest : Bytes)
    (h : (checkSum d).2 = some digest) :
    (sum d pre).map (fun bytes => bytes.take pre.length) = some pre := by
  simp [sum,h]

theorem checkSum_empty_padding :
    (checkSum new256).1.length = 64 ∧ (checkSum new256).1.buffered = 0 := ⟨rfl,rfl⟩

end GoLean.Crypto.Internal.Fips140.Sha256
