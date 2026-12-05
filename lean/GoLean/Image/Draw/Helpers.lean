import GoLean.Image.RectangleTransforms
import GoLean.Image.Color.SqDiff

namespace GoLean.Image.Draw

/-- Go 1.27.0 image/draw/draw.go:934–942. -/
def clamp (value : Int) : Int :=
  if value < 0 then 0 else if value > 65535 then 65535 else value

/-- Go 1.27.0 image/draw/draw.go:83–101. A present mask has a valid origin.
Coordinates and translations use native signed wrapping. -/
def clip (width : Nat) (r dst src : Rectangle) (sp : Point)
    (mask : Option Rectangle) (mp : Option Point) : Rectangle × Point × Option Point :=
  let first := rectangleIntersect r dst
  let second := rectangleIntersect first (rectangleAdd width src (pointSub width r.lower sp))
  let masked := mask.bind fun bounds => mp.map fun origin =>
    rectangleIntersect second (rectangleAdd width bounds (pointSub width r.lower origin))
  let clipped := masked.getD second
  let shift := pointSub width clipped.lower r.lower
  if pointEq shift (pt 0 0) then (clipped, sp, mp)
  else (clipped, pointAdd width sp shift, mp.map fun p => pointAdd width p shift)

inductive ImageEquality
  | distinct | equal | incomparable

/-- Go 1.27.0 image/draw/draw.go:103–107. The equality result abstracts
Go interface comparison, including the panic for a noncomparable dynamic type. -/
def processBackward (width : Nat) (identity : ImageEquality) (r : Rectangle) (sp : Point) :
    Except String Bool :=
  match identity with
  | .incomparable => .error "incomparable"
  | .distinct => .ok false
  | .equal =>
    let source := rectangleAdd width r (pointSub width sp r.lower)
    .ok (rectangleOverlaps r source &&
      decide (sp.y < r.lower.y ∨ (sp.y = r.lower.y ∧ sp.x < r.lower.x)))

/-- Go 1.27.0 image/draw/draw.go:948–954. Conversion to uint32 preserves
the bits of the wrapped int32 difference. -/
def sqDiff (x y : BitVec 32) : BitVec 32 := GoLean.Image.Color.sqDiff x y

theorem clamp_bounds (value : Int) : 0 ≤ clamp value ∧ clamp value ≤ 65535 := by
  unfold clamp
  split
  · omega
  · split <;> omega

theorem clamp_saturates (value : Int) : clamp value = max 0 (min value 65535) := by
  unfold clamp
  split <;> (try split) <;> omega

theorem clip_noMaskOrigin (width : Nat) (r dst src : Rectangle) (sp : Point) :
    (clip width r dst src sp none none).2.2 = none := by
  simp only [clip, Option.bind_none, Option.getD_none, Option.map_none]
  split <;> rfl

/-- Points carried by a Go int lie in the signed native-width interval. -/
def clipSignedPoint (width : Nat) (p : Point) : Prop :=
  let half : Int := 2 ^ (width - 1)
  (-half) ≤ p.x ∧ p.x < half ∧ (-half) ≤ p.y ∧ p.y < half

private theorem clip_add_zero (width : Nat) (p : Point) (fits : clipSignedPoint width p) :
    pointAdd width p (pt 0 0) = p := by
  rcases p with ⟨x, y⟩
  let half : Int := 2 ^ (width - 1)
  change (-half) ≤ x ∧ x < half ∧ (-half) ≤ y ∧ y < half at fits
  rcases fits with ⟨xLow, xHigh, yLow, yHigh⟩
  change (⟨(x + 0 + half) % (2 * half) - half,
    (y + 0 + half) % (2 * half) - half⟩ : Point) = ⟨x, y⟩
  rw [Int.emod_eq_of_lt (by omega : 0 ≤ x + 0 + half) (by omega : x + 0 + half < 2 * half),
    Int.emod_eq_of_lt (by omega : 0 ≤ y + 0 + half) (by omega : y + 0 + half < 2 * half)]
  simp

private theorem clip_zero_shift (shift : Point) (zero : pointEq shift (pt 0 0) = true) :
    shift = pt 0 0 := by
  rcases shift with ⟨x, y⟩
  simp [pointEq, pt] at zero
  simp [pt, zero.1, zero.2]

/-- Without a mask, intersect destination and translated source bounds.
A supplied mask origin still moves by the wrapped change in the minimum. -/
theorem clip_withoutMask (width : Nat) (r dst src : Rectangle) (sp : Point) (mp : Option Point)
    (sourceFits : clipSignedPoint width sp)
    (maskFits : ∀ p, mp = some p → clipSignedPoint width p) :
    let clipped := rectangleIntersect (rectangleIntersect r dst)
      (rectangleAdd width src (pointSub width r.lower sp))
    let shift := pointSub width clipped.lower r.lower
    clip width r dst src sp none mp =
      (clipped, pointAdd width sp shift, mp.map fun p => pointAdd width p shift) := by
  simp only [clip, Option.bind_none, Option.getD_none]
  split
  · rename_i zero
    rw [clip_zero_shift _ zero, clip_add_zero width sp sourceFits]
    cases mp with
    | none => rfl
    | some p => simp [clip_add_zero width p (maskFits p rfl)]
  · rfl

/-- With a mask, translate each input against the original minimum before
intersecting. Both origins move by the final wrapped minimum change. -/
theorem clip_withMask (width : Nat) (r dst src mask : Rectangle) (sp mp : Point)
    (sourceFits : clipSignedPoint width sp) (maskFits : clipSignedPoint width mp) :
    let clipped := rectangleIntersect
      (rectangleIntersect (rectangleIntersect r dst)
        (rectangleAdd width src (pointSub width r.lower sp)))
      (rectangleAdd width mask (pointSub width r.lower mp))
    let shift := pointSub width clipped.lower r.lower
    clip width r dst src sp (some mask) (some mp) =
      (clipped, pointAdd width sp shift, some (pointAdd width mp shift)) := by
  simp only [clip, Option.bind_some, Option.map_some, Option.getD_some]
  split
  · rename_i zero
    rw [clip_zero_shift _ zero, clip_add_zero width sp sourceFits, clip_add_zero width mp maskFits]
  · rfl

theorem processBackward_distinct (width : Nat) (r : Rectangle) (sp : Point) :
    processBackward width .distinct r sp = .ok false := rfl

theorem processBackward_incomparable (width : Nat) (r : Rectangle) (sp : Point) :
    processBackward width .incomparable r sp = .error "incomparable" := rfl

theorem processBackward_equal (width : Nat) (r : Rectangle) (sp : Point) (backward : Bool) :
    processBackward width .equal r sp = .ok backward ↔
      (backward = true ↔
        rectangleOverlaps r (rectangleAdd width r (pointSub width sp r.lower)) = true ∧
        (sp.y < r.lower.y ∨ (sp.y = r.lower.y ∧ sp.x < r.lower.x))) := by
  cases backward <;> simp [processBackward, Bool.and_eq_true]

theorem sqDiff_spec (x y : BitVec 32) (hx : x.toNat ≤ 65535) (hy : y.toNat ≤ 65535) :
    (sqDiff x y).toNat = (x.toNat - y.toNat + (y.toNat - x.toNat)) ^ 2 / 4 :=
  GoLean.Image.Color.sqDiff_spec x y hx hy

end GoLean.Image.Draw
