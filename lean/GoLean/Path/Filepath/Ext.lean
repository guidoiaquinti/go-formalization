import GoLean.Path.Filepath.ToSlash

namespace GoLean.Path.Filepath

private def isSeparator (windows : Bool) (byte : BitVec 8) : Bool :=
  (byte == slash) || (windows && byte == 92)

private def scanExt (windows : Bool) (reversed suffix : List (BitVec 8)) : List (BitVec 8) :=
  match reversed with
  | [] => []
  | byte :: rest =>
    if isSeparator windows byte then []
    else if byte = 46 then byte :: suffix
    else scanExt windows rest (byte :: suffix)

def ext (windows : Bool) (path : List (BitVec 8)) : List (BitVec 8) :=
  scanExt windows path.reverse []

private def ordinary (windows : Bool) (byte : BitVec 8) : Bool :=
  !(isSeparator windows byte || byte == 46)

private theorem scanExt_firstMarker (windows : Bool) (reversed suffix : List (BitVec 8)) :
    scanExt windows reversed suffix =
      match reversed.dropWhile (ordinary windows) with
      | [] => []
      | marker :: _ =>
        if marker = 46 then marker :: ((reversed.takeWhile (ordinary windows)).reverse ++ suffix)
        else [] := by
  induction reversed generalizing suffix with
  | nil => rfl
  | cons byte rest ih =>
    by_cases sep : isSeparator windows byte = true
    · have notDot : byte ≠ (46 : BitVec 8) := by
        intro dot
        subst byte
        cases windows <;> simp [isSeparator, slash] at sep
      simp only [scanExt, sep, ite_true, List.dropWhile_cons, ordinary, Bool.true_or,
        Bool.not_true, Bool.false_eq_true, ite_false, notDot]
    · have nonSeparator : isSeparator windows byte = false := Bool.eq_false_iff.mpr sep
      by_cases dot : byte = 46#8
      · subst byte
        simp [scanExt, ordinary, isSeparator, slash]
      · simp [scanExt, ordinary, nonSeparator,
          dot, ih, List.reverse_cons, List.append_assoc]

/-- Search only up to the nearest slash or dot. A slash or exhaustion
    produces an empty extension, while a dot retains the scanned suffix. -/
theorem ext_unix_firstMarker (path : List (BitVec 8)) :
    ext false path =
      let ordinaryByte : BitVec 8 → Bool := fun b => !(b == 47 || b == 46)
      match path.reverse.dropWhile ordinaryByte with
      | [] => []
      | marker :: _ =>
        if marker = 46 then marker :: (path.reverse.takeWhile ordinaryByte).reverse
        else [] := by
  rw [ext, scanExt_firstMarker]
  have unixOrdinary : ordinary false = (fun b => !(b == 47 || b == 46)) := by
    funext byte
    simp [ordinary, isSeparator, slash]
  simp [unixOrdinary]

theorem ext_empty (windows : Bool) : ext windows [] = [] := rfl

theorem ext_trailingSlash (windows : Bool) (path : List (BitVec 8)) :
    ext windows (path ++ [slash]) = [] := by
  simp [ext, List.reverse_append, scanExt, isSeparator]

theorem ext_trailingDot (windows : Bool) (path : List (BitVec 8)) :
    ext windows (path ++ [46]) = [46] := by
  cases windows <;> simp [ext, List.reverse_append, scanExt, isSeparator, slash]

theorem ext_trailingWindowsSeparator (path : List (BitVec 8)) :
    ext true (path ++ [92]) = [] := by
  simp [ext, List.reverse_append, scanExt, isSeparator]

end GoLean.Path.Filepath
