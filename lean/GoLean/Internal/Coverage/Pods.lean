namespace GoLean.Internal.Coverage.Pods

structure File where
  path : String
  origin : Int

structure Counter where
  file : File
  pid : Nat

structure Pod where
  metaFile : String
  counters : List Counter

private def basename (path : String) : String :=
  ((path.splitOn "/").filter (· != "")).getLastD ""

private def validTag (tag : String) : Bool :=
  !tag.isEmpty && tag.toList.all (fun c => !([' ', '\t', '\n', '\r', '\x0c'].contains c))

private def metaTag (path : String) : Option String :=
  let base := basename path
  if base.startsWith "covmeta." then
    let tag := (base.drop 8).toString
    if validTag tag then some tag else none
  else none

private def digits (text : String) : Bool :=
  !text.isEmpty && text.toList.all Char.isDigit

private def counterTag (path : String) : Option (String × Nat) := do
  let base := basename path
  if !base.startsWith "covcounters." then none else
    match ((base.drop 12).toString.splitOn ".").reverse with
    | stamp :: pid :: parts => do
      let tag := String.intercalate "." parts.reverse
      if !(validTag tag && digits pid && digits stamp) then none else
        let number ← pid.toNat?
        if number ≤ 9223372036854775807 then some (tag, number) else none
    | _ => none

private def saveMetadata (found : List (String × String)) (file : File) :
    List (String × String) :=
  match metaTag file.path with
  | none => found
  | some tag =>
    if found.any (fun entry => entry.1 == tag) then found else (tag, file.path) :: found

private def metadata (files : List File) : List (String × String) :=
  files.foldl saveMetadata []

private def counterOrder (lhs rhs : Counter) : Bool :=
  if lhs.file.origin == rhs.file.origin then compare lhs.file.path rhs.file.path != .gt
  else decide (lhs.file.origin < rhs.file.origin)

/-- Go 1.27.0, src/internal/coverage/pods/pods.go:121–193.
Groups coverage filenames by tag. Warning output is modeled separately. -/
def collectPodsImpl (files : List File) : List Pod :=
  let counters := files.filterMap fun file => (counterTag file.path).map fun (tag, pid) =>
    (tag, (⟨file, pid⟩ : Counter))
  let pods := (metadata files).map fun (tag, path) =>
    ⟨path, ((counters.filter (fun entry => entry.1 == tag)).map Prod.snd).mergeSort counterOrder⟩
  pods.mergeSort (fun lhs rhs => compare lhs.metaFile rhs.metaFile != .gt)

/-- Go 1.27.0, src/internal/coverage/pods/pods.go:73–75. -/
def collectPodsFromFiles (paths : List String) : List Pod :=
  collectPodsImpl (paths.map (fun path => ⟨path, -1⟩))

theorem collectPodsImpl_empty : collectPodsImpl [] = [] := by simp [collectPodsImpl, metadata]
theorem collectPodsFromFiles_empty : collectPodsFromFiles [] = [] := by simp [collectPodsFromFiles, collectPodsImpl_empty]

private theorem saveMetadata_hasTag (found : List (String × String)) (file : File) (tag : String) :
    (saveMetadata found file).any (fun entry => entry.1 == tag) =
      (found.any (fun entry => entry.1 == tag) || metaTag file.path == some tag) := by
  cases h : metaTag file.path with
  | none => simp [saveMetadata, h]
  | some fileTag =>
    by_cases same : fileTag = tag
    · subst fileTag
      simp only [saveMetadata, h, beq_self_eq_true, Bool.or_true]
      split <;> simp_all
    · simp only [saveMetadata, h, Option.some_beq_some, beq_eq_false_iff_ne.mpr same, Bool.or_false]
      split <;> simp [same]

private theorem metadata_entry (files : List File) (found : List (String × String))
    (tag path : String) :
    (tag, path) ∈ files.foldl saveMetadata found ↔
      (tag, path) ∈ found ∨
      (found.any (fun entry => entry.1 == tag) = false ∧
        (files.find? (fun file => metaTag file.path == some tag)).map File.path = some path) := by
  induction files generalizing found with
  | nil => simp
  | cons file rest ih =>
    rw [List.foldl_cons, ih, saveMetadata_hasTag]
    cases h : metaTag file.path with
    | none => simp [saveMetadata, h]
    | some fileTag =>
      by_cases same : fileTag = tag
      · subst fileTag
        cases existsTag : found.any (fun entry => entry.1 == tag) <;>
          simp [saveMetadata, h, existsTag, eq_comm, or_comm]
      · have different : (fileTag == tag) = false := beq_eq_false_iff_ne.mpr same
        simp only [saveMetadata, h, Option.some_beq_some, different, Bool.or_false,
          List.find?_cons]
        split <;> simp [Ne.symm same]

private def countersFor (files : List File) (tag : String) : List Counter :=
  files.filterMap fun file =>
    match counterTag file.path with
    | some (found, pid) => if found = tag then some ⟨file, pid⟩ else none
    | none => none

private theorem matchingCounters (files : List File) (tag : String) :
    (((files.filterMap fun file => (counterTag file.path).map fun (found, pid) =>
      (found, (⟨file, pid⟩ : Counter))).filter (fun entry => entry.1 == tag)).map Prod.snd) =
      countersFor files tag := by
  induction files with
  | nil => rfl
  | cons file rest ih =>
    cases parsed : counterTag file.path with
    | none => simpa [countersFor, parsed] using ih
    | some pair =>
      rcases pair with ⟨found, pid⟩
      by_cases same : found = tag <;> simpa [same, countersFor, parsed] using ih

/-- Every pod takes the first metadata path of its tag. Its counters are all
the matching file/PID pairs, in the modeled order, including duplicates. -/
theorem collectPodsImpl_membership (files : List File) (pod : Pod) :
    pod ∈ collectPodsImpl files ↔
      ∃ tag,
        (files.find? (fun file => metaTag file.path == some tag)).map File.path = some pod.metaFile ∧
        pod.counters = (countersFor files tag).mergeSort counterOrder := by
  cases pod with
  | mk metaFile counters =>
    simp only [collectPodsImpl, List.mem_mergeSort, List.mem_map, Prod.exists,
      metadata, metadata_entry, List.not_mem_nil, false_or, List.any_nil, true_and,
      matchingCounters, Pod.mk.injEq]
    constructor
    · rintro ⟨tag, path, first, rfl, sorted⟩
      exact ⟨tag, first, sorted.symm⟩
    · rintro ⟨tag, first, sorted⟩
      exact ⟨tag, metaFile, first, rfl, sorted.symm⟩

/-- The explicit-file wrapper gives every input its unassigned origin before
looking up metadata, matching counter tags and ordering the results. -/
theorem collectPodsFromFiles_membership (paths : List String) (pod : Pod) :
    pod ∈ collectPodsFromFiles paths ↔
      ∃ tag,
        (paths.find? (fun path => metaTag path == some tag)) = some pod.metaFile ∧
        pod.counters = (countersFor (paths.map (fun path => ⟨path, -1⟩)) tag).mergeSort counterOrder := by
  rw [collectPodsFromFiles, collectPodsImpl_membership]
  simp [List.find?_map, Function.comp_def]

private theorem pathOrder_iff (a b : String) : (compare a b != .gt) = true ↔ a ≤ b := by
  have h := isLE_compareOfLessAndEq String.le_antisymm String.not_le String.le_total (x := a) (y := b)
  change (compare a b).isLE = true ↔ a ≤ b at h
  simpa [Ordering.isLE_iff_ne_gt] using h

private def counterLE (a b : Counter) : Prop :=
  a.file.origin < b.file.origin ∨
    (a.file.origin = b.file.origin ∧ a.file.path ≤ b.file.path)

private theorem counterOrder_iff (a b : Counter) : counterOrder a b = true ↔ counterLE a b := by
  by_cases same : a.file.origin = b.file.origin
  · simpa [counterOrder, counterLE, same] using pathOrder_iff a.file.path b.file.path
  · simp [counterOrder, counterLE, same]

private theorem counters_sorted (counters : List Counter) :
    (counters.mergeSort counterOrder).Pairwise counterLE := by
  have trans : ∀ a b c, counterOrder a b = true → counterOrder b c = true →
      counterOrder a c = true := by
    intro a b c ab bc
    simp only [counterOrder_iff, counterLE] at *
    rcases ab with less | ⟨eq, paths⟩ <;> rcases bc with less' | ⟨eq', paths'⟩
    · exact Or.inl (by omega)
    · exact Or.inl (by omega)
    · exact Or.inl (by omega)
    · exact Or.inr ⟨eq.trans eq', Std.le_trans paths paths'⟩
  have total : ∀ a b, (counterOrder a b || counterOrder b a) = true := by
    intro a b
    simp only [Bool.or_eq_true, counterOrder_iff, counterLE]
    rcases Int.lt_trichotomy a.file.origin b.file.origin with less | eq | greater
    · exact Or.inl (Or.inl less)
    · rcases Std.le_total (a := a.file.path) (b := b.file.path) with paths | paths
      · exact Or.inl (Or.inr ⟨eq, paths⟩)
      · exact Or.inr (Or.inr ⟨eq.symm, paths⟩)
    · exact Or.inr (Or.inl greater)
  simpa only [counterOrder_iff] using List.pairwise_mergeSort trans total counters

theorem collectPodsImpl_sorted (files : List File) :
    (collectPodsImpl files).Pairwise (fun a b => a.metaFile ≤ b.metaFile) ∧
      ∀ pod ∈ collectPodsImpl files, pod.counters.Pairwise counterLE := by
  constructor
  · let order := fun (a b : Pod) => compare a.metaFile b.metaFile != .gt
    have trans : ∀ a b c, order a b = true → order b c = true → order a c = true := by
      intro a b c ab bc
      exact (pathOrder_iff _ _).mpr (String.le_trans ((pathOrder_iff _ _).mp ab)
        ((pathOrder_iff _ _).mp bc))
    have total : ∀ a b, (order a b || order b a) = true := by
      intro a b
      simpa only [order, Bool.or_eq_true, pathOrder_iff] using String.le_total a.metaFile b.metaFile
    unfold collectPodsImpl
    exact (List.pairwise_mergeSort trans total _).imp (fun h => (pathOrder_iff _ _).mp h)
  · intro pod member
    obtain ⟨tag, _, sorted⟩ := (collectPodsImpl_membership files pod).mp member
    rw [sorted]
    exact counters_sorted (countersFor files tag)

theorem collectPodsFromFiles_sorted (paths : List String) :
    (collectPodsFromFiles paths).Pairwise (fun a b => a.metaFile ≤ b.metaFile) ∧
      ∀ pod ∈ collectPodsFromFiles paths, pod.counters.Pairwise counterLE :=
  collectPodsImpl_sorted (paths.map (fun path => ⟨path, -1⟩))

theorem collectPodsFromFiles_unassigned (paths : List String)
    (pod : Pod) (member : pod ∈ collectPodsFromFiles paths)
    (counter : Counter) (inPod : counter ∈ pod.counters) : counter.file.origin = -1 := by
  obtain ⟨tag, _, sorted⟩ := (collectPodsFromFiles_membership paths pod).mp member
  rw [sorted, List.mem_mergeSort] at inPod
  obtain ⟨file, inFiles, parsed⟩ := List.mem_filterMap.mp inPod
  obtain ⟨path, _, rfl⟩ := List.mem_map.mp inFiles
  cases h : counterTag path with
  | none => simp [h] at parsed
  | some result =>
    rcases result with ⟨found, pid⟩
    by_cases same : found = tag <;> simp [h, same] at parsed
    rw [← parsed]

private theorem metadata_distinct (files : List File) (found : List (String × String))
    (distinct : found.Pairwise (fun a b => a.2 ≠ b.2))
    (tags : ∀ entry ∈ found, metaTag entry.2 = some entry.1) :
    (files.foldl saveMetadata found).Pairwise (fun a b => a.2 ≠ b.2) := by
  induction files generalizing found with
  | nil => exact distinct
  | cons file rest ih =>
    rw [List.foldl_cons]
    apply ih
    · cases h : metaTag file.path with
      | none => simpa [saveMetadata, h] using distinct
      | some tag =>
        simp only [saveMetadata, h]
        split
        · exact distinct
        · rename_i absent
          rw [List.pairwise_cons]
          refine ⟨?_, distinct⟩
          intro entry member samePath
          have sameTag : entry.1 = tag := by
            have parsed := tags entry member
            rw [← samePath, h] at parsed
            exact (Option.some.inj parsed).symm
          apply absent
          exact List.any_eq_true.mpr ⟨entry, member, by simp [sameTag]⟩
    · intro entry member
      cases h : metaTag file.path with
      | none => exact tags entry (by simpa [saveMetadata, h] using member)
      | some tag =>
        simp only [saveMetadata, h] at member
        split at member
        · exact tags entry member
        · rcases List.mem_cons.mp member with rfl | old
          · exact h
          · exact tags entry old

theorem collectPodsImpl_distinct (files : List File) :
    (collectPodsImpl files).Pairwise (fun a b => a.metaFile ≠ b.metaFile) := by
  have inputs := metadata_distinct files [] (by simp) (by simp)
  unfold collectPodsImpl
  apply (List.mergeSort_perm _ _).pairwise_iff (fun h => Ne.symm h) |>.mpr
  rw [List.pairwise_map]
  exact inputs

theorem collectPodsFromFiles_distinct (paths : List String) :
    (collectPodsFromFiles paths).Pairwise (fun a b => a.metaFile ≠ b.metaFile) :=
  collectPodsImpl_distinct (paths.map (fun path => ⟨path, -1⟩))

end GoLean.Internal.Coverage.Pods
