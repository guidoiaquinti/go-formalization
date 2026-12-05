import Init.Omega

namespace GoLean.Go.Types.CheckerSlices

structure Diagnostic where
  category : String
  offset : Nat
  deriving DecidableEq, Repr

inductive IndexOperand where
  | integer (type : String) (value : Int)
  | dynamic (type : String)
  | unknown
  | integralFloat (value : Int)
  | fractional
  | nonNumeric
  deriving Repr

structure IndexResult where
  type : String
  constant : Option Int
  diagnostic : Option Diagnostic
  deriving DecidableEq, Repr

private def badIndex (category : String) (offset : Nat) : IndexResult :=
  ⟨"invalid type", none, some ⟨category, offset⟩⟩

private def checkInteger (type : String) (n limit : Int) (offset : Nat) : IndexResult :=
  if n < 0 then badIndex "negative" offset
  else if limit ≥ 0 ∧ n ≥ limit then badIndex "bounds" offset
  else ⟨type, some n, none⟩

/-- Go 1.27.0, go/types/index.go:420–479. Inputs distinguish integer
constants after type selection, dynamic integers, and untyped conversion outcomes.
All supplied integral constants fit the ordinary target int representation. -/
def checkerIndex (operand : IndexOperand) (limit : Int) (offset : Nat) : IndexResult :=
  match operand with
  | .integer type n => checkInteger type n limit offset
  | .integralFloat n => checkInteger "int" n limit offset
  | .dynamic type => ⟨type, none, none⟩
  | .unknown => ⟨"invalid type", none, none⟩
  | .fractional => badIndex "fraction" offset
  | .nonNumeric => badIndex "conversion" offset

theorem checkerIndex_integer (type : String) (n limit : Int) (pos : Nat)
    (nonnegative : n ≥ 0) (within : limit < 0 ∨ n < limit) :
    checkerIndex (.integer type n) limit pos = ⟨type, some n, none⟩ := by
  have rangeOK : ¬(limit ≥ 0 ∧ n ≥ limit) := by omega
  simp [checkerIndex, checkInteger, show ¬ n < 0 by omega, rangeOK]

theorem checkerIndex_integralFloat (n limit : Int) (pos : Nat)
    (nonnegative : n ≥ 0) (within : limit < 0 ∨ n < limit) :
    checkerIndex (.integralFloat n) limit pos = ⟨"int", some n, none⟩ :=
  checkerIndex_integer "int" n limit pos nonnegative within

theorem checkerIndex_exclusive_bound (type : String) (n limit : Int) (pos : Nat)
    (bounded : limit ≥ 0) (outside : n ≥ limit) :
    checkerIndex (.integer type n) limit pos =
      ⟨"invalid type", none, some ⟨"bounds", pos⟩⟩ := by
  simp [checkerIndex, checkInteger, badIndex, show ¬ n < 0 by omega, bounded, outside]

theorem checkerIndex_dynamic_and_invalid (type : String) (limit : Int) (pos : Nat) :
    checkerIndex (.dynamic type) limit pos = ⟨type, none, none⟩ ∧
    checkerIndex .unknown limit pos = ⟨"invalid type", none, none⟩ ∧
    checkerIndex .fractional limit pos = ⟨"invalid type", none, some ⟨"fraction", pos⟩⟩ ∧
    checkerIndex .nonNumeric limit pos = ⟨"invalid type", none, some ⟨"conversion", pos⟩⟩ := by
  simp [checkerIndex, badIndex]

theorem checkerIndex_negative (type : String) (n limit : Int) (pos : Nat) (negative : n < 0) :
    checkerIndex (.integer type n) limit pos =
      ⟨"invalid type", none, some ⟨"negative", pos⟩⟩ := by
  simp [checkerIndex, checkInteger, badIndex, negative]

inductive SliceBase where
  | array (element : String) (length : Int) (addressable : Bool)
  | arrayPointer (element : String) (length : Int)
  | slice (name : String)
  | string (length : Int)
  | other

structure Bound where
  operand : IndexOperand
  position : Nat

structure SliceResult where
  type : Option String
  diagnostics : List Diagnostic
  deriving DecidableEq, Repr

private def sliceBound (bound : Option Bound) (missing : Option Int) (capacity : Int) :
    Option Int × List Diagnostic :=
  match bound with
  | none => (missing, [])
  | some b =>
    let r := checkerIndex b.operand (if capacity < 0 then -1 else capacity + 1) b.position
    (r.constant, r.diagnostic.toList)

private def orderError (earlier later : Option Int) (laterBound : Option Bound) : Option Diagnostic :=
  match earlier, later, laterBound with
  | some a, some b, some p => if b < a then some ⟨"order", p.position⟩ else none
  | _, _, _ => none

private def sliceBounds (type : String) (capacity : Int)
    (low high maxBound : Option Bound) : SliceResult :=
  let defaultHigh := if capacity < 0 then none else some capacity
  let (l, ld) := sliceBound low (some 0) capacity
  let (h, hd) := sliceBound high defaultHigh capacity
  let (m, md) := sliceBound maxBound defaultHigh capacity
  let order := (orderError l h high).orElse fun _ =>
    (orderError l m maxBound).orElse fun _ => orderError h m maxBound
  ⟨some type, ld ++ hd ++ md ++ order.toList⟩

/-- Go 1.27.0, go/types/index.go:233–400. The ordinary slice base is
already resolved. A present maximum represents a syntactically valid full slice. -/
def checkerSliceExpr (base : SliceBase) (position : Nat)
    (low high maxBound : Option Bound) : SliceResult :=
  match base with
  | .array element length true | .arrayPointer element length =>
    sliceBounds ("[]" ++ element) length low high maxBound
  | .array _ _ false | .other => ⟨none, [⟨"nonsliceable", position⟩]⟩
  | .slice name => sliceBounds name (-1) low high maxBound
  | .string length =>
    match maxBound with
    | some m => ⟨none, [⟨"slice", m.position⟩]⟩
    | none => sliceBounds "string" length low high none

def intBound (index : Int) (position : Nat) : Bound :=
  ⟨.integer "int" index, position⟩

theorem checkerSliceExpr_array_bounds (elem : String) (length low high : Int)
    (p lp hp : Nat) (loNonnegative : 0 ≤ low) (ordered : low ≤ high) (fits : high ≤ length) :
    checkerSliceExpr (.array elem length true) p
      (some (intBound low lp)) (some (intBound high hp)) none =
      ⟨some ("[]" ++ elem), []⟩ := by
  have capOK : ¬length < 0 := by omega
  have lowFits : length + 1 < 0 ∨ low < length + 1 := by omega
  have highFits : length + 1 < 0 ∨ high < length + 1 := by omega
  have highNonnegative : high ≥ 0 := by omega
  simp [checkerSliceExpr, sliceBounds, sliceBound, intBound, capOK, orderError,
    checkerIndex_integer "int" low (length+1) lp loNonnegative lowFits,
    checkerIndex_integer "int" high (length+1) hp highNonnegative highFits,
    show ¬high < low by omega]

theorem checkerSliceExpr_high_outside (elem : String) (length high : Int) (p hp : Nat)
    (nonnegative : length ≥ 0) (outside : high > length) :
    checkerSliceExpr (.array elem length true) p none (some (intBound high hp)) none =
      ⟨some ("[]" ++ elem), [⟨"bounds", hp⟩]⟩ := by
  simp [checkerSliceExpr, sliceBounds, sliceBound, intBound, orderError,
    show ¬length < 0 by omega,
    checkerIndex_exclusive_bound "int" high (length + 1) hp (by omega) (by omega)]

theorem checkerSliceExpr_full_order (name : String) (p lp hp mp : Nat) (l h m : Int)
    (lo : l ≥ 0) (loHi : l ≤ h) (loMax : l ≤ m) (reversed : m < h) :
    checkerSliceExpr (.slice name) p (some (intBound l lp))
      (some (intBound h hp)) (some (intBound m mp)) =
      ⟨some name, [⟨"order", mp⟩]⟩ := by
  have hNonnegative : h ≥ 0 := by omega
  have mNonnegative : m ≥ 0 := by omega
  simp [checkerSliceExpr, sliceBounds, sliceBound, intBound, orderError,
    checkerIndex_integer "int" l (-1) lp lo (by omega),
    checkerIndex_integer "int" h (-1) hp hNonnegative (by omega),
    checkerIndex_integer "int" m (-1) mp mNonnegative (by omega),
    show ¬h < l by omega, show ¬m < l by omega, reversed]

theorem checkerSliceExpr_invalid_bases (type : String) (length : Int) (p : Nat)
    (low high : Option Bound) (maximum : Bound) :
    checkerSliceExpr (.array type length false) p low high (some maximum) =
      ⟨none, [⟨"nonsliceable", p⟩]⟩ ∧
    checkerSliceExpr (.string length) p low high (some maximum) =
      ⟨none, [⟨"slice", maximum.position⟩]⟩ := by
  simp [checkerSliceExpr]

inductive ScalarKind where
  | integer
  | boolean
  deriving DecidableEq

structure Element where
  key : Option Bound
  position : Nat
  value : ScalarKind
  valuePosition : Nat

structure ElementsResult where
  extent : Int
  diagnostics : List Diagnostic
  deriving DecidableEq, Repr

private def elementIndex (length next : Int) (e : Element) :
    Int × Bool × Option Diagnostic :=
  match e.key with
  | some key =>
    let r := checkerIndex key.operand length key.position
    match r.constant, r.diagnostic with
    | some i, _ => (i, true, none)
    | none, some d => (next, false, some d)
    | none, none =>
      (next, false, if r.type == "invalid type" then none else some ⟨"variable", e.position⟩)
  | none =>
    if length ≥ 0 ∧ next ≥ length then (next, false, some ⟨"oversize", e.position⟩)
    else (next, true, none)

private def walkElements (length : Int) (target : ScalarKind) (forms : List Element) (index extent : Int)
    (visited : List Int) : ElementsResult :=
  match forms with
  | [] => ⟨extent, []⟩
  | e :: tail =>
    let (chosen, valid, indexError) := elementIndex length index e
    let duplicate := if valid && visited.contains chosen then [⟨"duplicate", e.position⟩] else []
    let assignment := if e.value = target then [] else [⟨"assignment", e.valuePosition⟩]
    let rest := walkElements length target tail (chosen + 1) (max extent (chosen + 1))
      (if valid then chosen :: visited else visited)
    ⟨rest.extent, indexError.toList ++ duplicate ++ assignment ++ rest.diagnostics⟩

/-- Go 1.27.0, go/types/literals.go:349–410. The element assignment
is modeled for integer and Boolean literals. Keys can resolve as constants,
dynamic indexes or errors. -/
def checkerIndexedElts (length : Int) (target : ScalarKind) (elements : List Element) : ElementsResult :=
  walkElements length target elements 0 0 []

theorem checkerIndexedElts_duplicate_order (i length : Int) (first second wrongValue : Nat)
    (nonnegative : 0 ≤ i) (within : length < 0 ∨ i < length) :
    checkerIndexedElts length .integer
      [⟨some (intBound i first), first, .integer, first⟩,
        ⟨some (intBound i second), second, .boolean, wrongValue⟩] =
      ⟨i + 1, [⟨"duplicate", second⟩, ⟨"assignment", wrongValue⟩]⟩ := by
  have h : max 0 (i + 1) = i + 1 := by omega
  simp [checkerIndexedElts, walkElements, elementIndex, intBound, h,
    checkerIndex_integer "int" i length first nonnegative within,
    checkerIndex_integer "int" i length second nonnegative within]

theorem checkerIndexedElts_invalid_key_continues (p q : Nat) (length : Int) (h : length ≥ 2) :
    checkerIndexedElts length .integer [⟨some ⟨.dynamic "int", p⟩, p, .integer, p⟩, ⟨none, q, .integer, q⟩] =
      ⟨2, [⟨"variable", p⟩]⟩ := by
  have fits : ¬ (length ≥ 0 ∧ (1 : Int) ≥ length) := by omega
  simp [checkerIndexedElts, walkElements, elementIndex, checkerIndex, fits] <;> omega

theorem checkerIndexedElts_key_outside (p : Nat) (i length : Int)
    (bounded : length ≥ 0) (outside : i ≥ length) :
    checkerIndexedElts length .integer [⟨some (intBound i p), p, .integer, p⟩] =
      ⟨1, [⟨"bounds", p⟩]⟩ := by
  simp [checkerIndexedElts, walkElements, elementIndex, intBound,
    checkerIndex_exclusive_bound "int" i length p bounded outside] <;> omega

def implicitElements (positions : List Nat) : List Element :=
  positions.map (fun p => ⟨none, p, .integer, p⟩)

private theorem walk_implicit (positions : List Nat) (next : Int) (visited : List Int)
    (before : ∀ i ∈ visited, i < next) :
    walkElements (-1) .integer (implicitElements positions) next next visited =
      ⟨next + (Int.ofNat positions.length), []⟩ := by
  induction positions generalizing next visited with
  | nil => simp [implicitElements, walkElements]
  | cons p tail ih =>
    have missing : ¬ next ∈ visited := fun h => (Int.lt_irrefl next) (before next h)
    have later (i : Int) (membership : i ∈ next :: visited) : i < next + 1 := by
      rcases List.mem_cons.mp membership with eq | old
      · omega
      · have := before i old
        omega
    have extent : max next (next + 1) = next + 1 := by omega
    simp [implicitElements, walkElements, elementIndex, missing, extent]
    simp [implicitElements] at ih
    rw [ih (next + 1) (next :: visited) later]
    simp
    omega

theorem checkerIndexedElts_implicit_extent (positions : List Nat) :
    checkerIndexedElts (-1) .integer (implicitElements positions) = ⟨Int.ofNat positions.length, []⟩ := by
  simpa [checkerIndexedElts] using walk_implicit positions 0 [] (by simp)

end GoLean.Go.Types.CheckerSlices
