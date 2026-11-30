import GoLean.Math.Exp
import GoLean.Math.FloorCeil
import GoLean.Math.Log
import GoLean.Math.RandV2.Word

namespace GoLean.Math.RandV2

open GoLean.Math

structure ZipfState where
  imax : Nat
  v : Nat
  q : Nat
  s : Nat
  oneminusQ : Nat
  oneminusQinv : Nat
  hxm : Nat
  hx0minusHxm : Nat

private def one : Nat := 0x3ff0000000000000
private def half : Nat := 0x3fe0000000000000

private def logBits (arm64 : Bool) (word : Nat) : Nat :=
  (logWord arm64 (BitVec.ofNat 64 word)).getD 0

private def expBits (arm64 fused : Bool) (word : Nat) : Nat :=
  expWord arm64 fused (BitVec.ofNat 64 word)

private def less (left right : Nat) : Bool :=
  signedUnits left < signedUnits right

/-- Go 1.27.0 src/math/rand/v2/zipf.go:27–29. Values are binary64
    encodings; the modeled domain keeps intermediate values finite. -/
def zipfH (arm64 fused : Bool) (z : ZipfState) (x : Nat) : Nat :=
  multiplyWords (expBits arm64 fused (multiplyWords z.oneminusQ
    (logBits arm64 (addWords z.v x)))) z.oneminusQinv

/-- Go 1.27.0 src/math/rand/v2/zipf.go:31–33. -/
def zipfHinv (arm64 fused : Bool) (z : ZipfState) (x : Nat) : Nat :=
  subtractWords (expBits arm64 fused (multiplyWords z.oneminusQinv
    (logBits arm64 (multiplyWords z.oneminusQ x)))) z.v

/-- Go 1.27.0 src/math/rand/v2/zipf.go:39–54. The source is supplied to
    the draw relation separately; the constructor does not pull from it. -/
def newZipf (arm64 fused : Bool) (s v imax : Nat) : Option ZipfState := do
  if !less one s || less v one then none else
    let difference := subtractWords one s
    let z : ZipfState := ⟨roundSigned (Int.ofNat (imax * 2^1074)) 1, v, s, 0,
      difference, divideWords one difference, 0, 0⟩
    let hxm := zipfH arm64 fused z (addWords z.imax half)
    let hx0minusHxm := subtractWords (subtractWords (zipfH arm64 fused z half)
      (expBits arm64 fused (multiplyWords (logBits arm64 z.v) (negateWord z.q)))) hxm
    let s := subtractWords one (zipfHinv arm64 fused z (subtractWords
      (zipfH arm64 fused z (addWords one half))
      (expBits arm64 fused (multiplyWords (negateWord z.q) (logBits arm64 (addWords z.v one))))))
    some { z with hxm, hx0minusHxm, s }

private def zipfDraw (arm64 fused : Bool) (z : ZipfState) : List Nat → Nat → String × Nat × Nat
  | [], draws => ("source", 0, draws + 1)
  | w :: rest, draws =>
    let r := (randFloat64 (some (newRand (some (.word w))))).value
    let rWord := roundSigned (Int.ofNat (r * 2^1021)) 1
    let ur := multiplyAddWords arm64 rWord z.hx0minusHxm z.hxm
    let x := zipfHinv arm64 fused z ur
    let k := floorWord (BitVec.ofNat 64 (addWords x half))
    let accepted := if !less z.s (subtractWords k x) then true else
      let threshold := subtractWords (zipfH arm64 fused z (addWords k half))
        (expBits arm64 fused (multiplyWords (negateWord (logBits arm64 (addWords k z.v))) z.q))
      !less ur threshold
    if accepted then
      ("ok", (signedUnits k).toNat / 2^1074, draws + 1)
    else zipfDraw arm64 fused z rest (draws + 1)

/-- Go 1.27.0 src/math/rand/v2/zipf.go:58–77. A finite supplied callback
    stream reports the attempt to draw beyond its end. -/
def zipfUint64 (arm64 fused : Bool) (state : Option ZipfState) (words : List Nat) :
    String × Nat × Nat :=
  match state with
  | none => ("nil", 0, 0)
  | some z => zipfDraw arm64 fused z words 0

theorem zipfH_fields (arm64 fused : Bool) (z : ZipfState) (x : Nat) :
    zipfH arm64 fused {z with imax := 0, s := 0, hxm := 0, hx0minusHxm := 0} x =
      zipfH arm64 fused z x := rfl

theorem zipfHinv_fields (arm64 fused : Bool) (z : ZipfState) (x : Nat) :
    zipfHinv arm64 fused {z with imax := 0, s := 0, hxm := 0, hx0minusHxm := 0} x =
      zipfHinv arm64 fused z x := rfl

theorem newZipf_requiresS (arm64 fused : Bool) (s v imax : Nat)
    (invalid : less one s = false) : newZipf arm64 fused s v imax = none := by
  simp [newZipf, invalid]

theorem zipfUint64_nil (arm64 fused : Bool) (words : List Nat) :
    zipfUint64 arm64 fused none words = ("nil", 0, 0) := rfl

end GoLean.Math.RandV2
