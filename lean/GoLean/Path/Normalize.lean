import GoLean.Path.Parts
import GoLean.Path.Filepath.Clean

namespace GoLean.Path

/-- Slash-only path normalization, shared with the non-Windows filepath model. -/
def clean (path : List (BitVec 8)) : List (BitVec 8) :=
  Filepath.cleanPath false path

def dir (path : List (BitVec 8)) : List (BitVec 8) :=
  clean (split path).1

def join (elements : List (List (BitVec 8))) : List (BitVec 8) :=
  let parts := elements.filter (fun part => !part.isEmpty)
  if parts.isEmpty then [] else clean (List.intercalate [47] parts)

theorem clean_spec (path : List (BitVec 8)) :
    clean path = Filepath.slashCleanSpec path :=
  Filepath.cleanPath_slash_spec path

theorem clean_empty : clean [] = [46] := Filepath.cleanPath_empty false

theorem clean_rootParent : clean [47, 46, 46] = [47] := Filepath.cleanPath_rootParent

theorem dir_empty : dir [] = [46] := rfl
theorem dir_root_file : dir [47, 120] = [47] := by decide

/-- Find the directory boundary in the original byte string, then normalize
its prefix. Dot components in the discarded suffix do not affect that cut. -/
theorem dir_last_slash (path : List (BitVec 8)) :
    dir path = clean (path.take (path.length - path.reverse.findIdx (· == 47))) := by
  simp [dir, split_at_last_slash]

theorem join_empty (elements : List (List (BitVec 8)))
    (empty : ∀ part ∈ elements, part = []) : join elements = [] := by
  have filtered : elements.filter (fun part => !part.isEmpty) = [] := by
    apply List.filter_eq_nil_iff.mpr
    intro part member
    simp [empty part member]
  simp [join, filtered]

/-- Emit a separator before each subsequent nonempty element. -/
private def joinTail : List (List (BitVec 8)) → List (BitVec 8)
  | [] => []
  | [] :: rest => joinTail rest
  | (first :: part) :: rest => 47 :: first :: (part ++ joinTail rest)

private theorem joinTail_intercalate (first : List (BitVec 8))
    (elements : List (List (BitVec 8))) :
    List.intercalate [47] (first :: elements.filter (fun part => !part.isEmpty)) =
      first ++ joinTail elements := by
  induction elements generalizing first with
  | nil => simp [joinTail]
  | cons element rest ih =>
    cases element with
    | nil => simpa [List.filter, joinTail] using ih first
    | cons byte part =>
      simp [List.filter, joinTail, List.intercalate_cons_cons]
      exact ih part

/-- Search for the first nonempty element, then fix its position as the start
of the joined byte string. Each later nonempty element contributes a slash
and its original bytes, even when it starts with a slash itself. -/
private def joinInput : List (List (BitVec 8)) → Option (List (BitVec 8))
  | [] => none
  | [] :: rest => joinInput rest
  | (first :: part) :: rest => some (first :: (part ++ joinTail rest))

theorem join_spec (elements : List (List (BitVec 8))) :
    join elements = ((joinInput elements).map clean).getD [] := by
  induction elements with
  | nil => rfl
  | cons element rest ih =>
    cases element with
    | nil => simpa [join, List.filter, joinInput] using ih
    | cons byte part =>
      simp [join, List.filter, joinInput]
      exact congrArg (fun tail => clean (byte :: tail)) (joinTail_intercalate part rest)

end GoLean.Path
