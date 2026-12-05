import GoLean.Encoding.Binary.EndianRead
import GoLean.Encoding.Binary.EndianPut
import GoLean.Encoding.Binary.IntDataSize

namespace GoLean.Encoding.Binary

inductive FastForm
  | scalar | pointer | slice | unsupported
  deriving DecidableEq

private def boolBit (value : Nat) : Nat := if value = 0 then 0 else 1

private def decodeCell (big : Bool) (kind : FastKind) (cells : List (BitVec 8))
    (index : Nat) : Option Nat := do
  let width := fastWidth kind
  let raw ← readWord big width (cells.drop (index * width))
  pure (if kind = .bool then boolBit raw else raw)

private def decodedPrefix (big : Bool) (kind : FastKind) (cells : List (BitVec 8))
    (index : Nat) : List Nat → Bool × List Nat
  | [] => (false, [])
  | value :: rest =>
    match decodeCell big kind cells index with
    | none => (true, value :: rest)
    | some value =>
      let (panic, next) := decodedPrefix big kind cells (index + 1) rest
      (panic, value :: next)

/-- Status is unsupported, success, or bounds panic. Values are raw words. -/
def decodeFast (big : Bool) (kind : FastKind) (form : FastForm)
    (cells : List (BitVec 8)) (values : List Nat) : String × List Nat :=
  if kind = .unsupported ∨ form = .unsupported ∨ form = .scalar then ("unsupported", values)
  else
    let count :=
      if form = .pointer then 1
      else if kind = .uint8 then min values.length cells.length
      else if kind = .bool ∨ kind = .int8 then min values.length cells.length
      else values.length
    let (failed, decoded) := decodedPrefix big kind cells 0 (values.take count)
    let byteLengthPanic := form = .slice ∧ (kind = .bool ∨ kind = .int8) ∧ values.length < cells.length
    (if failed ∨ byteLengthPanic then "bounds" else "ok", decoded ++ values.drop count)

private def encodedWords (big : Bool) (kind : FastKind) :
    List Nat → List (BitVec 8) → Bool × List (BitVec 8)
  | [], cells => (false, cells)
  | value :: rest, cells =>
    let width := fastWidth kind
    let word := if kind = .bool then boolBit value else value
    let (ok, written) := putWord big width word cells
    if !ok then (true, cells)
    else
      let (failed, after) := encodedWords big kind rest (written.drop width)
      (failed, written.take width ++ after)

def encodeFast (big : Bool) (kind : FastKind) (form : FastForm)
    (values : List Nat) (cells : List (BitVec 8)) : String × List (BitVec 8) :=
  if kind = .unsupported ∨ form = .unsupported then ("ok", cells)
  else
    let selected := if form = .slice ∧ kind = .uint8 then values.take cells.length else values
    let (failed, after) := encodedWords big kind selected cells
    (if failed then "bounds" else "ok", after)

theorem decodeFast_value_is_unsupported (big : Bool) (kind : FastKind)
    (bytes : List (BitVec 8)) (values : List Nat) :
    decodeFast big kind .scalar bytes values = ("unsupported", values) := by
  simp [decodeFast]

theorem encodeFast_unsupported (big : Bool) (kind : FastKind)
    (values : List Nat) (bytes : List (BitVec 8)) :
    encodeFast big kind .unsupported values bytes = ("ok", bytes) := by
  simp [encodeFast]

private def fieldValue (big : Bool) (kind : FastKind) (bytes : List (BitVec 8)) : Nat :=
  let ordered := if big then bytes else bytes.reverse
  let value : Nat := ordered.foldl (fun word byte => word * 256 + byte.toNat) 0
  if kind = .bool then (if value = 0 then 0 else 1) else value

/-- The complete fields available in the requested prefix, in order.
The first incomplete field contributes no result. -/
private def availableValues (big : Bool) (kind : FastKind) :
    Nat → List (BitVec 8) → List Nat
  | 0, _ => []
  | count + 1, bytes =>
    let width := fastWidth kind
    if width ≤ bytes.length then
      fieldValue big kind (bytes.take width) ::
        availableValues big kind count (bytes.drop width)
    else []

private theorem decodedPrefix_layout (big : Bool) (kind : FastKind)
    (bytes : List (BitVec 8)) (offset : Nat) (old : List Nat) :
    decodedPrefix big kind bytes offset old =
      let decoded := availableValues big kind old.length (bytes.drop (offset * fastWidth kind))
      (decide (decoded.length < old.length), decoded ++ old.drop decoded.length) := by
  induction old generalizing offset with
  | nil => simp [decodedPrefix, availableValues]
  | cons value tail ih =>
    have next : (offset + 1) * fastWidth kind = offset * fastWidth kind + fastWidth kind := by
      simp [Nat.add_mul]
    by_cases fits : fastWidth kind ≤ bytes.length - offset * fastWidth kind
    · simp [decodedPrefix, decodeCell, readWord, Nat.not_lt_of_ge fits, availableValues,
        fits, fieldValue, Nat.mul_comm _ 256, boolBit, ih, next, List.drop_drop]
    · have short := Nat.lt_of_not_ge fits
      simp [decodedPrefix, decodeCell, readWord, availableValues, fits, short]

theorem decodeFast_layout (big : Bool) (kind : FastKind) (form : FastForm)
    (bytes : List (BitVec 8)) (old : List Nat) :
    decodeFast big kind form bytes old =
      if kind = .unsupported ∨ form = .unsupported ∨ form = .scalar then ("unsupported", old)
      else
        let count := if form = .pointer then 1
          else if kind ∈ [FastKind.uint8, .bool, .int8] then min old.length bytes.length
          else old.length
        let decoded := availableValues big kind (min count old.length) bytes
        let tooLong := form = .slice ∧ kind ∈ [FastKind.bool, .int8] ∧ old.length < bytes.length
        (if decoded.length < min count old.length ∨ tooLong then "bounds" else "ok",
          decoded ++ (old.take count).drop decoded.length ++ old.drop count) := by
  simp only [decodeFast, decodedPrefix_layout, List.length_take, Nat.zero_mul, List.drop_zero,
    List.mem_cons, List.not_mem_nil, or_false, List.append_assoc]
  split <;> try rfl
  by_cases pointer : form = .pointer
  · simp [pointer]
  · by_cases byteKind : kind = .uint8
    · simp [pointer, byteKind]
    · simp [pointer, byteKind]

private def fieldBytes (big : Bool) (kind : FastKind) (value : Nat) : List (BitVec 8) :=
  let width := fastWidth kind
  let word := if kind = .bool then (if value = 0 then 0 else 1) else value
  (List.range width).map (fun i =>
    BitVec.ofNat 8 (word / 256 ^ (if big then width - (i + 1) else i)))

private theorem fieldBytes_length (big : Bool) (kind : FastKind) (word : Nat) :
    (fieldBytes big kind word).length = fastWidth kind := by simp [fieldBytes]

private theorem putWord_field (big : Bool) (kind : FastKind) (value : Nat)
    (cells : List (BitVec 8)) (fits : fastWidth kind ≤ cells.length) :
    putWord big (fastWidth kind) (if kind = .bool then boolBit value else value) cells =
      (true, fieldBytes big kind value ++ cells.drop (fastWidth kind)) := by
  have sub (n i : Nat) : n - 1 - i = n - (i + 1) := by omega
  simp [putWord, Nat.not_lt_of_ge fits, fieldBytes, boolBit]
  change List.map (fun i => BitVec.ofNat 8 ((if kind = .bool then (if value = 0 then 0 else 1)
    else value) / 256 ^ (if big then fastWidth kind - 1 - i else i))) (List.range (fastWidth kind)) = _
  simp [sub]

private theorem encodedWords_layout (big : Bool) (kind : FastKind)
    (words : List Nat) (cells : List (BitVec 8)) (positive : 0 < fastWidth kind) :
    encodedWords big kind words cells =
      let count := cells.length / fastWidth kind
      (decide (count < words.length), (words.take count).flatMap (fieldBytes big kind) ++
        cells.drop (min count words.length * fastWidth kind)) := by
  induction words generalizing cells with
  | nil => simp [encodedWords]
  | cons word rest ih =>
    by_cases fits : fastWidth kind ≤ cells.length
    · have div := Nat.div_eq_sub_div positive fits
      simp [encodedWords, putWord_field big kind word cells fits, fieldBytes_length, ih,
        div, Nat.succ_min_succ, List.append_assoc, List.drop_drop, Nat.add_mul,
        Nat.add_comm (fastWidth kind)]
    · have short := Nat.lt_of_not_ge fits
      simp [encodedWords, putWord, short, Nat.div_eq_of_lt short]

/-- Every fitting field is encoded independently. The final partial field,
if any, contributes no bytes, leaving its entire destination tail intact. -/
theorem encodeFast_layout (big : Bool) (kind : FastKind) (form : FastForm)
    (words : List Nat) (cells : List (BitVec 8)) :
    encodeFast big kind form words cells =
      if kind = .unsupported ∨ form = .unsupported then ("ok", cells)
      else
        let selected := if form = .slice ∧ kind = .uint8 then words.take cells.length else words
        let count := cells.length / fastWidth kind
        (if count < selected.length then "bounds" else "ok",
          (selected.take count).flatMap (fieldBytes big kind) ++
            cells.drop (min count selected.length * fastWidth kind)) := by
  unfold encodeFast
  split
  · rfl
  · rename_i supported
    have positive : 0 < fastWidth kind := by
      cases kind <;> simp [fastWidth] at supported ⊢
    simp [encodedWords_layout _ _ _ _ positive]

end GoLean.Encoding.Binary
