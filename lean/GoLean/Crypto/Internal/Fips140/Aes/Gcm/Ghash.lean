import GoLean.Crypto.Internal.Fips140.Aes.Gcm.GhashMul

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def word (x : BitVec 128) (lane : Nat) : BitVec 32 :=
  (x >>> (lane * 32)).truncate 32

private def multiply (y h : BitVec 128) : BitVec 128 :=
  let term := fun (y0 y1 h0 h1 : BitVec 32) =>
    let lo := ghashMul y0 h0
    let hi := ghashMul y1 h1
    let mid := ghashMul (y0 ^^^ y1) (h0 ^^^ h1) ^^^ lo ^^^ hi
    (lo ^^^ (mid <<< 32), hi ^^^ (mid >>> 32))
  let (l0, l1) := term (word y 0) (word y 1) (word h 0) (word h 1)
  let (h0, h1) := term (word y 2) (word y 3) (word h 2) (word h 3)
  let (s0, s1) := term (word y 0 ^^^ word y 2) (word y 1 ^^^ word y 3)
    (word h 0 ^^^ word h 2) (word h 1 ^^^ word h 3)
  let mid0 := s0 ^^^ l0 ^^^ h0
  let mid1 := s1 ^^^ l1 ^^^ h1
  let l1 := l1 ^^^ mid0
  let h0 := h0 ^^^ mid1
  let z0 := l0 <<< 1
  let z1 := (l1 <<< 1) ||| (l0 >>> 63)
  let z2 := (h0 <<< 1) ||| (l1 >>> 63)
  let z3 := (h1 <<< 1) ||| (h0 >>> 63)
  let reduce := fun (w : BitVec 64) => w ^^^ (w >>> 1) ^^^ (w >>> 2) ^^^ (w >>> 7)
  let carry := fun (w : BitVec 64) => (w <<< 63) ^^^ (w <<< 62) ^^^ (w <<< 57)
  let z1 := z1 ^^^ carry z0
  let low := z2 ^^^ reduce z0 ^^^ carry z1
  let high := z3 ^^^ reduce z1
  high ++ low

private def absorb (h initial : BitVec 128) (input : List (BitVec 8)) : BitVec 128 :=
  (List.range ((input.length + 15) / 16)).foldl (fun acc i =>
    let bytes := (input.drop (i * 16)).take 16
    let packed := bytes.foldl (fun (block : BitVec 128) b =>
      (block <<< 8) ||| b.zeroExtend 128) 0
    let padded := packed <<< (8 * (16 - bytes.length))
    multiply (acc ^^^ padded) h) initial

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/ghash.go:73–179.
Clearing the destination also clears the key when both pointers alias.
The input slices are assumed disjoint from the destination. -/
def ghash (key : BitVec 128) (aliasesKey : Bool) (inputs : List (List (BitVec 8))) : BitVec 128 :=
  let h := if aliasesKey then 0 else key
  inputs.foldl (absorb h) 0

theorem ghash_noInputs (key : BitVec 128) (aliasesKey : Bool) :
    ghash key aliasesKey [] = 0 := rfl

theorem ghash_emptyInput (key : BitVec 128) (aliasesKey : Bool) (inputs : List (List (BitVec 8))) :
    ghash key aliasesKey ([] :: inputs) = ghash key aliasesKey inputs := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/ghash.go:15–20.
The public wrapper uses fresh output and records a non-approved operation. -/
def ghashPublic (key : BitVec 128) (inputs : List (List (BitVec 8))) : BitVec 128 × Bool :=
  (ghash key false inputs, false)

theorem ghashPublic_result (key : BitVec 128) (inputs : List (List (BitVec 8))) :
    ghashPublic key inputs = (ghash key false inputs, false) := rfl

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
