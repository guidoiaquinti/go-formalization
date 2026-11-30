import GoLean.Math.Big.FloatIEEE
import GoLean.Math.Exp
import GoLean.Math.Log
import GoLean.Math.RandV2.AbsInt32
import GoLean.Math.RandV2.Word
import GoLean.Math.RandV2.ZigguratTables

namespace GoLean.Math.RandV2

open GoLean.Math
open ZigguratTables

structure Sample where
  bits : Option Nat
  pulls : Nat

private def infinity : Nat := 0x7ff0000000000000
private def rn : Nat := 0x400b8a7c476d2be8
private def invRn : Nat := 0x3fd2972a8afc6175
private def re : Nat := 0x401ec9d9297ebb83

private def normalUniform (word : Nat) : Nat :=
  (randFloat64 (some (newRand (some (.word word))))).value

private def negativeLog (arm64 : Bool) (word : Nat) : Nat :=
  let numerator := normalUniform word
  if numerator == 0 then infinity else
    negateWord ((logWord arm64 (BitVec.ofNat 64 (roundSigned (numerator * 2^1021) 1))).getD 0)

private def from32 (word : Nat) : Nat :=
  let exponent := word / 2^23
  let fraction := word % 2^23
  if exponent == 0 then fraction * 2^925 else (2^23 + fraction) * 2^(exponent + 924)

private def round32 (units : Nat) (scale : Int) : Nat :=
  (GoLean.Math.Big.FloatIEEE.float32
    ⟨if units == 0 then .zero else .finite units scale, false, 0, 0, 0⟩).1

private def interpolate (arm64 : Bool) (bottom top word : Nat) : Nat :=
  let d := from32 (round32 (from32 top - from32 bottom) (-1074))
  let f := from32 (round32 (normalUniform word) (-53))
  let product := f * d
  if arm64 then round32 (from32 bottom * 2^1074 + product) (-2148)
  else round32 (from32 bottom + from32 (round32 product (-2148))) (-1074)

private def acceptance (arm64 fused : Bool) (bottom top random exponent : Nat) : Bool :=
  interpolate arm64 bottom top random <
    round32 (magnitudeUnits (expWord arm64 fused (BitVec.ofNat 64 exponent))) (-1074)

private def expSamples (arm64 fused : Bool) : List Nat → Nat → Sample
  | [], pulls => ⟨none, pulls + 1⟩
  | word :: rest, pulls =>
    let j : Nat := word % 2^32
    let i := word / 2^32 % 256
    let x := multiplyWords (roundSigned (j * 2^1074) 1) (roundSigned (from32 we[i]!) 1)
    if j < ke[i]! then ⟨some x, pulls + 1⟩ else
      match rest with
      | [] => ⟨none, pulls + 2⟩
      | u :: tail =>
        if i == 0 then
          let log := negativeLog arm64 u
          ⟨some (if log == infinity then infinity else addWords re log), pulls + 2⟩
        else if acceptance arm64 fused fe[i]! fe[i-1]! u (negateWord x) then
          ⟨some x, pulls + 2⟩
        else expSamples arm64 fused tail (pulls + 2)

private def normalTail (arm64 positive : Bool) : List Nat → Nat → Sample
  | [], pulls => ⟨none, pulls + 1⟩
  | [_], pulls => ⟨none, pulls + 2⟩
  | a :: b :: tail, pulls =>
    let log := negativeLog arm64 a
    let y := negativeLog arm64 b
    let x := if log == infinity then infinity else multiplyWords log invRn
    if y == infinity || (x != infinity && addWords y y ≥ multiplyWords x x) then
      let bits := if x == infinity then infinity else multiplyAddWords arm64 log invRn rn
      ⟨some (if positive then bits else negateWord bits), pulls + 2⟩
    else normalTail arm64 positive tail (pulls + 2)

private def normalSamples (arm64 fused : Bool) : List Nat → Nat → Sample
  | [], pulls => ⟨none, pulls + 1⟩
  | word :: rest, pulls =>
    let signed := BitVec.ofNat 32 word
    let j := signed.toInt
    let i := word / 2^32 % 128
    let x := multiplyWords (roundSigned (j * (2^1074 : Nat)) 1) (roundSigned (from32 wn[i]!) 1)
    if (absInt32 signed).toNat < kn[i]! then ⟨some x, pulls + 1⟩
    else if i == 0 then normalTail arm64 (j > 0) rest (pulls + 1)
    else match rest with
      | [] => ⟨none, pulls + 2⟩
      | u :: tail =>
        let exponent := multiplyWords (multiplyWords 0xbfe0000000000000 x) x
        if acceptance arm64 fused fn[i]! fn[i-1]! u exponent then ⟨some x, pulls + 2⟩
        else normalSamples arm64 fused tail (pulls + 2)

/-- Go 1.27.0 src/math/rand/v2/exp.go:30–46. The supplied words are
    successive callback results. An exhausted script counts the failed draw. -/
def randExpFloat64 (arm64 fused : Bool) (words : List Nat) : Sample :=
  expSamples arm64 fused words 0

/-- Go 1.27.0 src/math/rand/v2/normal.go:37–66. -/
def randNormFloat64 (arm64 fused : Bool) (words : List Nat) : Sample :=
  normalSamples arm64 fused words 0

/-- Go 1.27.0 src/math/rand/v2/rand.go:379 delegates to globalRand. -/
def globalExpFloat64 (arm64 fused : Bool) (words : List Nat) : Sample :=
  randExpFloat64 arm64 fused words

/-- Go 1.27.0 src/math/rand/v2/rand.go:370 delegates to globalRand. -/
def globalNormFloat64 (arm64 fused : Bool) (words : List Nat) : Sample :=
  randNormFloat64 arm64 fused words

theorem randExpFloat64_exhausted (arm64 fused : Bool) :
    randExpFloat64 arm64 fused [] = ⟨none, 1⟩ := rfl

theorem randNormFloat64_exhausted (arm64 fused : Bool) :
    randNormFloat64 arm64 fused [] = ⟨none, 1⟩ := rfl

theorem globalExpFloat64_delegates (arm64 fused : Bool) (words : List Nat) :
    globalExpFloat64 arm64 fused words = randExpFloat64 arm64 fused words := rfl

theorem globalNormFloat64_delegates (arm64 fused : Bool) (words : List Nat) :
    globalNormFloat64 arm64 fused words = randNormFloat64 arm64 fused words := rfl

end GoLean.Math.RandV2
