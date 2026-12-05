import GoLean.Path.Filepath.VolumeName

namespace GoLean.Path.Filepath

private def isSeparator (windows : Bool) (byte : BitVec 8) : Bool :=
  byte == slash || (windows && byte == 92)

private def components (windows : Bool) (pending : List (BitVec 8)) :
    List (BitVec 8) → List (List (BitVec 8))
  | [] => [pending.reverse]
  | byte :: rest =>
    if isSeparator windows byte then pending.reverse :: components windows [] rest
    else components windows (byte :: pending) rest

private structure CleanState where
  stack : List (List (BitVec 8))
  backing : Option (List (BitVec 8))

private def render (separator : BitVec 8) (rooted : Bool) (stack : List (List (BitVec 8))) :
    List (BitVec 8) :=
  (if rooted then [separator] else []) ++ List.intercalate [separator] stack.reverse

private def writeBacking (initial : List (BitVec 8)) :
    Option (List (BitVec 8)) → List (BitVec 8) → Option (List (BitVec 8))
  | some bytes, written => some (written ++ bytes.drop written.length)
  | none, written =>
    if initial.take written.length == written then none
    else some (written ++ List.replicate (initial.length - written.length) 0)

private def addComponent (separator : BitVec 8) (rooted : Bool)
    (initial : List (BitVec 8)) (state : CleanState) (part : List (BitVec 8)) : CleanState :=
  let stack := part :: state.stack
  let written := render separator rooted stack
  ⟨stack, writeBacking initial state.backing written⟩

private def cleanStep (separator : BitVec 8) (rooted : Bool)
    (initial : List (BitVec 8)) (state : CleanState) (part : List (BitVec 8)) : CleanState :=
  if part.isEmpty || part == [46] then state
  else if part == [46, 46] then
    match state.stack with
    | top :: rest =>
      if top == [46, 46] then addComponent separator rooted initial state part
      else { state with stack := rest }
    | [] => if rooted then state else addComponent separator rooted initial state part
  else addComponent separator rooted initial state part

private def protectRelative (backing path : List (BitVec 8)) : List (BitVec 8) :=
  if (backing.takeWhile fun byte => !isSeparator true byte).contains 58 then [46, 92] ++ path
  else if (backing.head?.any (isSeparator true)) && backing[1]? == some 63 && backing[2]? == some 63 then
    [92, 46] ++ path
  else path

def cleanPath (windows : Bool) (path : List (BitVec 8)) : List (BitVec 8) :=
  let separator := if windows then 92 else slash
  let volume := (volumeName windows path).length
  let body := path.drop volume
  if body.isEmpty then
    if volume > 1 && path.head?.any (isSeparator windows) &&
        (path[1]?).any (isSeparator windows) then fromSlash separator path
    else path ++ [46]
  else
    let rooted := body.head?.any (isSeparator windows)
    let initial := if rooted then [separator] else []
    let backing := writeBacking body none initial
    let state := (components windows [] body).foldl (cleanStep separator rooted body) ⟨[], backing⟩
    let written := render separator rooted state.stack
    let final := if written.isEmpty then [46] else written
    let backing := if written.isEmpty then writeBacking body state.backing final else state.backing
    let safe :=
      if windows && volume == 0 then
        match backing with
        | none => final
        | some storage => protectRelative storage final
      else final
    fromSlash separator (path.take volume ++ safe)

/-- Resolve a single slash-separated component in forward output order. -/
private def resolveComponent (rooted : Bool) (out : List (List (BitVec 8))) (part : List (BitVec 8)) :
    List (List (BitVec 8)) :=
  if part = [] ∨ part = [46#8] then out
  else if part = [46#8, 46#8] then
    match out.getLast? with
    | none => if rooted then [] else [part]
    | some last => if last = [46#8, 46#8] then out ++ [part] else out.dropLast
  else out ++ [part]

private theorem components_slash (pending path : List (BitVec 8)) :
    components false pending path = List.splitOnPPrepend (· == slash) path pending := by
  induction path generalizing pending with
  | nil => rfl
  | cons byte rest ih =>
    simp [components, isSeparator, List.splitOnPPrepend_cons_eq_ite, ih]

private theorem resolve_step (rooted : Bool) (initial : List (BitVec 8))
    (state : CleanState) (part : List (BitVec 8)) :
    (cleanStep slash rooted initial state part).stack.reverse =
      resolveComponent rooted state.stack.reverse part := by
  rcases state with ⟨stack, backing⟩
  by_cases ignored : part = [] ∨ part = [46#8]
  · rcases ignored with rfl | rfl <;> simp [cleanStep, resolveComponent]
  · have intermediate : part.isEmpty = false ∧ (part == [46#8]) = false := by
      simpa using ignored
    by_cases parent : part = [46#8, 46#8]
    · subst part
      cases stack with
      | nil => cases rooted <;> simp [cleanStep, resolveComponent, addComponent]
      | cons top rest =>
        by_cases topParent : top = [46#8, 46#8] <;>
          simp [cleanStep, resolveComponent, addComponent, topParent]
    · simp [cleanStep, resolveComponent, addComponent, ignored, intermediate, parent]

private theorem resolve_fold (rooted : Bool) (initial : List (BitVec 8))
    (parts : List (List (BitVec 8))) (state : CleanState) :
    (parts.foldl (cleanStep slash rooted initial) state).stack.reverse =
      parts.foldl (resolveComponent rooted) state.stack.reverse := by
  induction parts generalizing state with
  | nil => rfl
  | cons part rest ih =>
    simp only [List.foldl_cons, ih, resolve_step]

/-- Split the original bytes at slashes, cancel parent components against
the preceding ordinary component, and retain unresolved parents only for
relative paths. Render the remaining components in their original order. -/
def slashCleanSpec (path : List (BitVec 8)) : List (BitVec 8) :=
  let rooted := path.head?.any (· == slash)
  let parts := path.splitOnP (· == slash)
  let resolved := parts.foldl (resolveComponent rooted) []
  let body := List.intercalate [slash] resolved
  if rooted then slash :: body else if body.isEmpty then [46#8] else body

theorem cleanPath_slash_spec (path : List (BitVec 8)) :
    cleanPath false path = slashCleanSpec path := by
  cases path with
  | nil => decide
  | cons byte rest =>
    simp only [cleanPath, Bool.false_eq_true, ite_false, volumeName_unix, List.length_nil,
      List.drop_zero, List.isEmpty_cons, List.head?_cons, Option.any_some,
      isSeparator, Bool.false_and, Bool.or_false, List.take_zero, List.nil_append,
      fromSlash_nativeSlash, render, resolve_fold, components_slash,
      List.splitOnPPrepend_nil_right, slashCleanSpec, List.reverse_nil]
    by_cases equal : byte = slash <;> simp [equal]

theorem cleanPath_empty (windows : Bool) : cleanPath windows [] = [46] := by
  cases windows <;> decide

theorem cleanPath_rootParent : cleanPath false [47, 46, 46] = [47] := by decide

theorem cleanPath_windowsColon :
    cleanPath true [97, 47, 46, 46, 47, 99, 58] = [46, 92, 99, 58] := by decide

theorem cleanPath_windowsDevice :
    cleanPath true [47, 97, 47, 46, 46, 47, 63, 63, 47, 97] =
      [92, 46, 92, 63, 63, 92, 97] := by decide

theorem cleanPath_windowsStaleColon :
    cleanPath true [46, 47, 102, 111, 111, 58, 98, 97, 114, 47, 46, 46] = [46, 92, 46] := by
  decide

theorem cleanPath_windowsStaleDevice :
    cleanPath true [92, 46, 92, 63, 63, 92, 46, 46] = [92, 46, 92] := by decide

end GoLean.Path.Filepath
