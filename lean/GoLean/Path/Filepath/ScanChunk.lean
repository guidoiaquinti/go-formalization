import Init.Data.BitVec.Basic
import Init.Data.List.Lemmas

namespace GoLean.Path.Filepath

private def splitChunk (windows inRange : Bool) (reversed : List (BitVec 8)) :
    List (BitVec 8) → List (BitVec 8) × List (BitVec 8)
  | [] => (reversed.reverse, [])
  | byte :: rest =>
    if byte = 42#8 && !inRange then (reversed.reverse, byte :: rest)
    else if byte = 92#8 && !windows then
      match rest with
      | [] => ((byte :: reversed).reverse, [])
      | escaped :: tail => splitChunk windows inRange (escaped :: byte :: reversed) tail
    else
      let next := if byte = 91#8 then true else if byte = 93#8 then false else inRange
      splitChunk windows next (byte :: reversed) rest

def scanChunk (windows : Bool) (pattern : List (BitVec 8)) :
    Bool × List (BitVec 8) × List (BitVec 8) :=
  let body := pattern.dropWhile (· == 42#8)
  (pattern.head? == some 42#8, splitChunk windows false [] body)

theorem scanChunk_empty (windows : Bool) : scanChunk windows [] = (false, [], []) := rfl

theorem scanChunk_stars (windows : Bool) :
    scanChunk windows [42#8, 42#8] = (true, [], []) := by
  cases windows <;> decide

theorem scanChunk_escape :
    scanChunk false [92#8, 42#8, 120#8] = (false, [92#8, 42#8, 120#8], []) ∧
    scanChunk true [92#8, 42#8, 120#8] = (false, [92#8], [42#8, 120#8]) := by decide

theorem scanChunk_class (windows : Bool) :
    scanChunk windows [91#8, 42#8, 93#8, 42#8] = (false, [91#8, 42#8, 93#8], [42#8]) := by
  cases windows <;> decide

/-- Position of the first unquoted star outside a bracket class, or the
length when the scan reaches the end. A quoted byte cannot change class state. -/
private def chunkBoundary (windows inRange : Bool) : List (BitVec 8) → Nat
  | [] => 0
  | byte :: rest =>
    if !inRange && byte == 42#8 then 0
    else if !windows && byte == 92#8 then
      match rest with
      | [] => 1
      | _ :: tail => 2 + chunkBoundary windows inRange tail
    else
      1 + chunkBoundary windows ((inRange || byte == 91#8) && byte != 93#8) rest

private theorem splitChunk_boundary (windows inRange : Bool)
    (reversed bytes : List (BitVec 8)) :
    splitChunk windows inRange reversed bytes =
      (reversed.reverse ++ bytes.take (chunkBoundary windows inRange bytes),
        bytes.drop (chunkBoundary windows inRange bytes)) := by
  cases bytes with
  | nil => simp [splitChunk, chunkBoundary]
  | cons byte rest =>
    have step : (decide (byte = 91#8) || !decide (byte = 93#8) && inRange) =
        ((inRange || byte == 91#8) && byte != 93#8) := by
      by_cases openBracket : byte = 91#8 <;> by_cases closeBracket : byte = 93#8 <;>
        simp_all [Bool.beq_eq_decide_eq]
    by_cases stop : byte = 42#8 ∧ inRange = false
    · obtain ⟨rfl, rfl⟩ := stop
      rw [splitChunk.eq_def, chunkBoundary.eq_def]
      simp
    · have ordinary : ¬ (inRange = false ∧ byte = 42#8) := fun h => stop ⟨h.2, h.1⟩
      by_cases quoted : byte = 92#8 ∧ windows = false
      · obtain ⟨rfl, rfl⟩ := quoted
        cases rest with
        | nil => simp [splitChunk, chunkBoundary]
        | cons next tail =>
          have ih := splitChunk_boundary false inRange (next :: 92#8 :: reversed) tail
          simp [splitChunk, chunkBoundary, ih, Nat.add_comm 2,
            List.append_assoc]
      · have ih := splitChunk_boundary windows
          ((inRange || byte == 91#8) && byte != 93#8) (byte :: reversed) rest
        have noEscape : ¬ (windows = false ∧ byte = 92#8) := fun h => quoted ⟨h.2, h.1⟩
        rw [splitChunk.eq_def, chunkBoundary.eq_def]
        simp [stop, ordinary, quoted, noEscape, Nat.add_comm 1]
        rw [step, ih]
        simp [List.append_assoc]
termination_by bytes.length

theorem scanChunk_spec (windows : Bool) (pattern : List (BitVec 8)) :
    scanChunk windows pattern =
      let leading := pattern.takeWhile (· == 42#8)
      let body := pattern.drop leading.length
      let cut := chunkBoundary windows false body
      (!leading.isEmpty, body.take cut, body.drop cut) := by
  have body : pattern.dropWhile (· == 42#8) = pattern.drop (pattern.takeWhile (· == 42#8)).length := by
    rw [List.dropWhile_eq_drop_findIdx_not, List.takeWhile_eq_take_findIdx_not]
    simp [Nat.min_eq_left List.findIdx_le_length]
  rw [scanChunk, splitChunk_boundary, body]
  cases pattern <;> simp
  rename_i first rest
  by_cases star : first = 42#8 <;> simp [star]

end GoLean.Path.Filepath
