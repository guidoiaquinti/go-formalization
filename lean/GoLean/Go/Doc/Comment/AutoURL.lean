import GoLean.Go.Doc.Comment.IsScheme
import GoLean.Go.Doc.Comment.URLBytes
import Init.Data.List.Lemmas

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

private def hostEnd (input : Bytes) : Option Nat := do
  let colon ← ([3, 4, 5, 6] : List Nat).find? fun i => input[i]? == some 58#8
  if input.length < 7 || (input.drop colon).take 3 != [58#8, 47#8, 47#8] ||
      !isScheme ((input.take colon).map (fun b => UInt8.ofNat b.toNat)) then none
  else
    let start := colon + 3
    let host := input.drop start
    let first ← host.head?
    if !isHost first || isPunct first then none
    else
      let run := host.takeWhile isHost
      return start + (run.reverse.dropWhile isPunct).length

private def bracketStep (stack : Bytes) (b : BitVec 8) : Option Bytes :=
  if b == 40#8 then some (41#8 :: stack)
  else if b == 123#8 then some (125#8 :: stack)
  else if b == 91#8 then some (93#8 :: stack)
  else if b == 41#8 || b == 125#8 || b == 93#8 then
    match stack with
    | first :: rest => if first == b then some rest else none
    | [] => none
  else some stack

private def scanPath : Bytes → Nat → Nat → Bytes → Nat
  | [], _, last, _ => last
  | b :: rest, index, last, stack =>
    if isPunct b then scanPath rest (index + 1) last stack
    else if !isPath b then last
    else
      match bracketStep stack b with
      | none => last
      | some next =>
        let last := if next.isEmpty then index + 1 else last
        scanPath rest (index + 1) last next

/-- Go 1.27.0, src/go/doc/comment/parse.go:974–1054.
    A successful result is the recognized prefix, with sentence
    punctuation and incomplete path groups left outside. -/
def autoURL (input : Bytes) : Option Bytes := do
  let host ← hostEnd input
  return input.take (scanPath (input.drop host) host host [])

private def pathStep (stack : Bytes) (b : BitVec 8) : Option Bytes :=
  if isPunct b then some stack
  else if isPath b then bracketStep stack b else none

private def acceptingEnds : Bytes → Nat → Bytes → List Nat
  | [], _, _ => []
  | b :: rest, index, stack =>
    match pathStep stack b with
    | none => []
    | some next =>
      let remaining := acceptingEnds rest (index + 1) next
      if next.isEmpty && !isPunct b then (index + 1) :: remaining else remaining

private theorem orLast (new old : Nat) (ends : List Nat) :
    ends.getLast?.getD new = ((new :: ends).getLast?).getD old := by
  cases ends <;> simp [List.getLast?_cons]

private theorem scanPath_spec (input : Bytes) (index last : Nat) (stack : Bytes) :
    scanPath input index last stack = (acceptingEnds input index stack).getLast?.getD last := by
  induction input generalizing index last stack with
  | nil => rfl
  | cons b rest ih =>
    cases punct : isPunct b with
    | true => simp [scanPath, acceptingEnds, pathStep, punct, ih]
    | false =>
      cases path : isPath b with
      | false => simp [scanPath, acceptingEnds, pathStep, punct, path]
      | true =>
        cases result : bracketStep stack b with
        | none => simp [scanPath, acceptingEnds, pathStep, punct, path, result]
        | some next =>
          cases empty : next.isEmpty <;>
            simp [scanPath, acceptingEnds, pathStep, punct, path, result, empty, ih]
          exact orLast _ _ _

/-- Independently check a path prefix by consuming all bytes with the
    bracket transition. A candidate has an empty final stack and ends
    with a non-punctuation byte. -/
private def balancedEnd (stack path : Bytes) : Prop :=
  path.foldl (fun running b => running.bind (pathStep · b)) (some stack) = some [] ∧
  ∃ last, path.getLast? = some last ∧ isPunct last = false

private theorem balancedEnd_cons (stack next tail : Bytes) (b : BitVec 8)
    (step : pathStep stack b = some next) (nonempty : tail ≠ []) :
    balancedEnd stack (b :: tail) ↔ balancedEnd next tail := by
  cases tail with
  | nil => contradiction
  | cons first tail =>
    simp [balancedEnd, step, List.getLast?_cons_cons]

private theorem acceptingEnds_member (input : Bytes) (index endIndex : Nat) (stack : Bytes) :
    endIndex ∈ acceptingEnds input index stack ↔
      ∃ count, 0 < count ∧ count ≤ input.length ∧ endIndex = index + count ∧
        balancedEnd stack (input.take count) := by
  induction input generalizing index stack with
  | nil => simp [acceptingEnds, balancedEnd]
  | cons b rest ih =>
    cases trans : pathStep stack b with
    | none =>
      simp only [acceptingEnds, trans, List.not_mem_nil, false_iff, not_exists]
      intro count good
      cases count with
      | zero => omega
      | succ count =>
        have impossible : ((rest.take count).foldl
            (fun running byte => running.bind (pathStep · byte)) none) = none := by
          induction rest.take count with
          | nil => rfl
          | cons first tail ih => exact ih
        simp [balancedEnd, trans, impossible] at good
    | some next =>
      simp only [acceptingEnds, trans]
      constructor
      · intro member
        by_cases boundary : next.isEmpty && !isPunct b
        · rw [ite_eq_left boundary] at member
          rcases List.mem_cons.mp member with equal | following
          · have parts : next.isEmpty = true ∧ isPunct b = false := by simpa using boundary
            have empty : next = [] := by simpa using parts.1
            exact ⟨1, by simp, by simp, equal,
              by simpa [balancedEnd, trans, empty] using parts.2⟩
          · obtain ⟨count, positive, inside, position, valid⟩ := (ih _ _).mp following
            cases count with
            | zero => omega
            | succ count =>
              exact ⟨count + 2, by omega, by simp_all, by omega,
                (balancedEnd_cons stack next _ b trans (by
                  cases rest <;> simp_all)).mpr valid⟩
        · rw [ite_eq_right boundary] at member
          obtain ⟨count, positive, inside, position, valid⟩ := (ih _ _).mp member
          cases count with
          | zero => omega
          | succ count =>
            exact ⟨count + 2, by omega, by simp_all, by omega,
              (balancedEnd_cons stack next _ b trans (by
                  cases rest <;> simp_all)).mpr valid⟩
      · rintro ⟨count, positive, inside, position, valid⟩
        cases count with
        | zero => omega
        | succ count =>
          cases count with
          | zero =>
            have both : next = [] ∧ isPunct b = false := by
              simpa [balancedEnd, trans] using valid
            simp [both.1, both.2, position]
          | succ count =>
            have before : balancedEnd next (rest.take (count + 1)) := by
              exact (balancedEnd_cons stack next _ b trans (by
                cases rest <;> simp_all)).mp valid
            have found := (ih (index + 1) next).mpr
              ⟨count + 1, by omega, by simp_all, by omega, before⟩
            split <;> simp [found]

private theorem acceptingEnds_ascending (input : Bytes) (index : Nat) (stack : Bytes) :
    (acceptingEnds input index stack).Pairwise (· < ·) := by
  induction input generalizing index stack with
  | nil => simp [acceptingEnds]
  | cons b rest ih =>
    cases step : pathStep stack b with
    | none => simp [acceptingEnds, step]
    | some next =>
      simp only [acceptingEnds, step]
      split
      · apply List.pairwise_cons.mpr
        refine ⟨?_, ih _ _⟩
        intro stop candidate
        obtain ⟨count, positive, _, position, _⟩ :=
          (acceptingEnds_member rest (index + 1) stop next).mp candidate
        omega
      · exact ih _ _

/-- The selected prefix ends at the final valid path endpoint or at
    the host if there are no path endpoints. The endpoint set can
    independently be checked by folding over each candidate prefix. -/
theorem autoURL_spec (input : Bytes) :
    autoURL input = (hostEnd input).map (fun host =>
      input.take (((acceptingEnds (input.drop host) host []).getLast?).getD host)) ∧
    (∀ host stop, stop ∈ acceptingEnds (input.drop host) host [] ↔
      ∃ count, 0 < count ∧ count ≤ (input.drop host).length ∧ stop = host + count ∧
        balancedEnd [] ((input.drop host).take count)) ∧
    (∀ host, (acceptingEnds (input.drop host) host []).Pairwise (· < ·)) := by
  constructor
  · cases h : hostEnd input <;> simp [autoURL, h, scanPath_spec]
  · refine ⟨?_, ?_⟩
    · intro host stop
      exact acceptingEnds_member (input.drop host) host stop []
    · intro host
      exact acceptingEnds_ascending (input.drop host) host []

end GoLean.Go.Doc.Comment
