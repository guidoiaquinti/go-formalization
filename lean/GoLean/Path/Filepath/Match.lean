import GoLean.Path.Filepath.ScanChunk
import GoLean.Path.Filepath.MatchChunk

namespace GoLean.Path.Filepath

private inductive Attempt where
  | mismatch
  | badPattern
  | accepted (rest : List Nat)

private def attempt (windows final : Bool) (chunk name : List Nat) : Attempt :=
  let (rest, matched, bad) := matchChunk windows chunk name
  if bad then .badPattern
  else if matched && (!final || rest.isEmpty) then .accepted rest
  else .mismatch

private def seekAfterStar (windows final : Bool) (separator : Nat) (chunk : List Nat) :
    List Nat → Attempt
  | [] => .mismatch
  | byte :: tail =>
    if byte = separator then .mismatch
    else
      match attempt windows final chunk tail with
      | .mismatch => seekAfterStar windows final separator chunk tail
      | result => result

/-- Candidate suffixes are ordered by bytes skipped, stopping before
the first separator. The original, unskipped name is tried separately. -/
private def starCandidates (separator : Nat) : List Nat → List (List Nat)
  | [] => []
  | byte :: tail => if byte = separator then [] else tail :: starCandidates separator tail

private def usefulAttempt (windows final : Bool) (chunk candidate : List Nat) : Option Attempt :=
  match attempt windows final chunk candidate with
  | .mismatch => none
  | result => some result

private theorem seekAfterStar_candidates (windows final : Bool) (separator : Nat)
    (chunk name : List Nat) :
    seekAfterStar windows final separator chunk name =
      ((starCandidates separator name).findSome? (usefulAttempt windows final chunk)).getD
        .mismatch := by
  induction name with
  | nil => rfl
  | cons byte tail ih =>
    by_cases separatorByte : byte = separator
    · simp [seekAfterStar, starCandidates, separatorByte]
    · cases outcome : attempt windows final chunk tail <;>
        simp [seekAfterStar, starCandidates, separatorByte, usefulAttempt, outcome, ih]

private def matchLoop (windows : Bool) (separator : Nat) :
    Nat → List (BitVec 8) → List Nat → Bool × Bool
  | 0, _, _ => (false, false)
  | _ + 1, [], name => (name.isEmpty, false)
  | fuel + 1, first :: tail, name =>
    let (star, rawChunk, pattern) := scanChunk windows (first :: tail)
    if star && rawChunk.isEmpty then (!(name.contains separator), false)
    else
      let chunk := rawChunk.map BitVec.toNat
      let final := pattern.isEmpty
      let current := attempt windows final chunk name
      let result :=
        match current with
        | .mismatch => if star then seekAfterStar windows final separator chunk name else .mismatch
        | other => other
      match result with
      | .accepted rest => matchLoop windows separator fuel pattern rest
      | .badPattern => (false, true)
      | .mismatch => (false, false)

private theorem matchLoop_candidates (windows : Bool) (separator fuel : Nat)
    (first : BitVec 8) (tail : List (BitVec 8)) (name : List Nat) :
    matchLoop windows separator (fuel + 1) (first :: tail) name =
      let (star, rawChunk, remaining) := scanChunk windows (first :: tail)
      if star && rawChunk.isEmpty then (!(name.contains separator), false)
      else
        let chunk := rawChunk.map BitVec.toNat
        let final := remaining.isEmpty
        let candidates := name :: (if star then starCandidates separator name else [])
        match (candidates.findSome? (usefulAttempt windows final chunk)).getD .mismatch with
        | .accepted suffix => matchLoop windows separator fuel remaining suffix
        | .badPattern => (false, true)
        | .mismatch => (false, false) := by
  simp only [matchLoop]
  cases scanChunk windows (first :: tail) with
  | mk star result =>
    rcases result with ⟨chunk, remaining⟩
    cases star <;>
      cases tested : attempt windows remaining.isEmpty (chunk.map BitVec.toNat) name <;>
      simp [usefulAttempt, tested, seekAfterStar_candidates]

def matchPath (windows : Bool) (pattern name : List (BitVec 8)) : Bool × Bool :=
  matchLoop windows (if windows then 92 else 47) (pattern.length + 1) pattern (name.map BitVec.toNat)

theorem matchPath_candidates (windows : Bool) (first : BitVec 8)
    (tail name : List (BitVec 8)) :
    matchPath windows (first :: tail) name =
      let separator := if windows then 92 else 47
      let bytes := name.map BitVec.toNat
      let (star, rawChunk, remaining) := scanChunk windows (first :: tail)
      if star && rawChunk.isEmpty then (!(bytes.contains separator), false)
      else
        let candidates := bytes :: (if star then starCandidates separator bytes else [])
        match (candidates.findSome?
          (usefulAttempt windows remaining.isEmpty (rawChunk.map BitVec.toNat))).getD .mismatch with
        | .accepted suffix => matchLoop windows separator (first :: tail).length remaining suffix
        | .badPattern => (false, true)
        | .mismatch => (false, false) :=
  matchLoop_candidates windows _ _ first tail _

theorem matchPath_empty (windows : Bool) (name : List (BitVec 8)) :
    matchPath windows [] name = (name.isEmpty, false) := by
  simp [matchPath, matchLoop]

theorem matchPath_trailingStar :
    matchPath false [42] [97, 47, 98] = (false, false) ∧
    matchPath true [42] [97, 47, 98] = (true, false) := by decide

theorem matchPath_terminalConsumption :
    matchPath false [42, 97, 98] [97, 98, 97, 98] = (true, false) ∧
    matchPath false [97, 98] [97, 98, 97, 98] = (false, false) := by decide

theorem matchPath_errorOrder :
    matchPath false [97, 42, 91] [98] = (false, false) ∧
    matchPath false [97, 91] [98] = (false, true) := by decide

end GoLean.Path.Filepath
