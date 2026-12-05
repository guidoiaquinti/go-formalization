import GoLean.Path.Filepath.Split
import GoLean.Path.Filepath.Base
import GoLean.Path.Filepath.Ext

namespace GoLean.Path

/-- Go 1.27.0, src/path/path.go:145–148. The slash-only filepath profile has
no volume prefix and splits at the byte after the final slash. -/
def split (path : List (BitVec 8)) : List (BitVec 8) × List (BitVec 8) :=
  Filepath.splitPath false path

/-- Go 1.27.0, src/path/path.go:192–209. The slash-only profile handles the
empty path, strips trailing slashes, and then extracts the final component. -/
def base (path : List (BitVec 8)) : List (BitVec 8) :=
  Filepath.baseName false path

/-- Go 1.27.0, src/path/path.go:179–186. The slash-only profile scans from
the end, returning a suffix at the first dot or stopping at a slash. -/
def ext (path : List (BitVec 8)) : List (BitVec 8) :=
  Filepath.ext false path

/-- The selected cut is one byte after the last slash. Searching from
    the end yields the full length when there is no slash, so that cut is zero. -/
theorem split_at_last_slash (path : List (BitVec 8)) :
    let cut := path.length - path.reverse.findIdx (· == 47)
    split path = (path.take cut, path.drop cut) := by
  unfold split Filepath.splitPath Filepath.splitIndex
  change (path.take (max 0 (path.length - (path.reverse.takeWhile (fun b => !(b == 47 || false))).length)),
    path.drop (max 0 (path.length - (path.reverse.takeWhile (fun b => !(b == 47 || false))).length))) = _
  simp only [Bool.or_false]
  have scanned : (path.reverse.takeWhile (fun b => !(b == (47 : BitVec 8)))).length = path.reverse.findIdx (· == 47) := by
    rw [List.takeWhile_eq_take_findIdx_not]
    simp only [Bool.not_not, List.length_take]
    exact Nat.min_eq_left List.findIdx_le_length
  rw [scanned, Nat.max_eq_right (Nat.zero_le _)]

theorem split_without_slash (path : List (BitVec 8)) (noSlash : 47 ∉ path) :
    split path = ([], path) := by
  rw [split_at_last_slash]
  have noReverse : (47 : BitVec 8) ∉ path.reverse := by simpa using noSlash
  have found : path.reverse.findIdx (· == 47) = path.length := by
    rw [← List.length_reverse]
    apply List.findIdx_eq_length.mpr
    intro byte member
    simpa using (fun eq : byte = (47 : BitVec 8) => noReverse (eq ▸ member))
  rw [found]
  simp

private theorem split_file (path : List (BitVec 8)) :
    (split path).2 = (path.reverse.takeWhile (fun b => !(b == (47 : BitVec 8)))).reverse := by
  unfold split Filepath.splitPath Filepath.splitIndex
  change path.drop (max 0 (path.length - (path.reverse.takeWhile (fun b => !(b == 47 || false))).length)) = _
  simp only [Bool.or_false]
  have selected : path.reverse.take (path.reverse.takeWhile (fun b => !(b == (47 : BitVec 8)))).length =
      path.reverse.takeWhile (fun b => !(b == (47 : BitVec 8))) := by
    rw [List.takeWhile_eq_take_findIdx_not]
    simp only [List.length_take, Nat.min_eq_left List.findIdx_le_length]
  rw [Nat.max_eq_right (Nat.zero_le _)]
  calc
    _ = (path.reverse.take (path.reverse.takeWhile (fun b => !(b == (47 : BitVec 8)))).length).reverse := by
      simp only [List.reverse_take, List.length_reverse, List.reverse_reverse]
    _ = _ := congrArg List.reverse selected

theorem base_last_element (path : List (BitVec 8)) :
    base path =
      if path = [] then [46] else
        let reversed := path.reverse.dropWhile (· == 47)
        if reversed = [] then [47] else (split reversed.reverse).2 := by
  let reversed := path.reverse.dropWhile (· == 47)
  rw [base, Filepath.baseName_unix_scan]
  change (if path.isEmpty then [46] else
    if (reversed.takeWhile (fun b => !(b == (47 : BitVec 8)))).reverse.isEmpty then [47] else
      (reversed.takeWhile (fun b => !(b == (47 : BitVec 8)))).reverse) =
    (if path = [] then [46] else if reversed = [] then [47] else (split reversed.reverse).2)
  rw [show (split reversed.reverse).2 = (reversed.takeWhile (fun b => !(b == (47 : BitVec 8)))).reverse by
    simpa using split_file reversed.reverse]
  have leafEmpty : (reversed.takeWhile (fun b => !(b == (47 : BitVec 8)))).reverse.isEmpty =
      reversed.isEmpty := by
    cases h : reversed with
    | nil => rfl
    | cons b rest =>
      have head := List.head?_dropWhile_not (· == (47 : BitVec 8)) path.reverse
      dsimp only [reversed] at h
      rw [h] at head
      have notSlash : b ≠ (47 : BitVec 8) := by simpa using head
      simpa [List.takeWhile_cons] using notSlash
  simp only [leafEmpty, List.isEmpty_iff]

theorem split_join (path : List (BitVec 8)) :
    (split path).1 ++ (split path).2 = path :=
  Filepath.splitPath_join false path

theorem split_lastSlash (dir suffix : List (BitVec 8)) (noSlash : 47 ∉ suffix) :
    split (dir ++ [47] ++ suffix) = (dir ++ [47], suffix) := by
  have keep : ∀ b ∈ suffix.reverse, !(b == (47 : BitVec 8)) := by
    intro b member
    have inSuffix : b ∈ suffix := by simpa using member
    simpa using (fun equal : b = (47 : BitVec 8) => noSlash (equal ▸ inSuffix))
  have scan : (List.takeWhile (fun b : BitVec 8 => !(b == 47))
      (suffix.reverse ++ (47 :: dir.reverse))).length = suffix.length := by
    rw [List.takeWhile_append_of_pos keep]
    simp
  have index : Filepath.splitIndex false (dir ++ [47] ++ suffix) = (dir ++ [47]).length := by
    unfold Filepath.splitIndex
    change max 0 ((dir ++ [47] ++ suffix).length -
      (List.takeWhile (fun b : BitVec 8 => !(b == 47 || false))
        (dir ++ [47] ++ suffix).reverse).length) = (dir ++ [47]).length
    simp only [List.reverse_append, List.reverse_cons, List.reverse_nil, List.nil_append,
      List.singleton_append, Bool.or_false]
    rw [scan]
    simp only [List.length_append, List.length_cons, List.length_nil, Nat.zero_add,
      Nat.max_eq_right (Nat.zero_le _)]
    omega
  unfold split Filepath.splitPath
  dsimp only
  rw [index]
  exact Prod.ext List.take_left List.drop_left

theorem base_empty : base [] = [46] := rfl

theorem base_trailingSlash (first : BitVec 8) (tail : List (BitVec 8)) :
    base ((first :: tail) ++ [47]) = base (first :: tail) := by
  simp +decide [base, Filepath.baseName, Filepath.volumeName, List.reverse_append]

theorem base_slashes (n : Nat) :
    base (List.replicate (n + 1) 47) = [47] := by
  induction n with
  | zero => rfl
  | succ n ih =>
    rw [List.replicate_succ', List.replicate_succ]
    exact (base_trailingSlash 47 (List.replicate n 47)).trans ih

theorem ext_last_dot (path : List (BitVec 8)) :
    ext path =
      let ordinaryByte : BitVec 8 → Bool := fun b => !(b == 47 || b == 46)
      match path.reverse.dropWhile ordinaryByte with
      | [] => []
      | marker :: _ =>
        if marker = 46 then marker :: (path.reverse.takeWhile ordinaryByte).reverse
        else [] :=
  Filepath.ext_unix_firstMarker path

theorem ext_trailingSlash (path : List (BitVec 8)) :
    ext (path ++ [47]) = [] :=
  Filepath.ext_trailingSlash false path

theorem ext_trailingDot (path : List (BitVec 8)) :
    ext (path ++ [46]) = [46] :=
  Filepath.ext_trailingDot false path

end GoLean.Path
