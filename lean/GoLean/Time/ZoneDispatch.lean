namespace GoLean.Time

-- Go 1.27.0, src/time/zoneinfo_read.go:367–375 and 520–525.
-- Byte lists represent Go strings. The request records the selected backend
-- and its arguments, treating the backend result as an independent input.
inductive ZoneRequest where
  | file (path : List Nat)
  | zip (source name : List Nat)
  | tzdata (source name : List Nat)

private def endsWith (source suffix : List Nat) : Bool :=
  (source.drop (source.length - suffix.length)) == suffix

def loadTzinfoFromDirOrZip (dir name : List Nat) : ZoneRequest :=
  if dir.length > 4 && endsWith dir [46, 122, 105, 112] then
    .zip dir name
  else
    .file (if dir.isEmpty then name else dir ++ [47] ++ name)

def loadTzinfo (name source : List Nat) : ZoneRequest :=
  if source.length ≥ 6 && endsWith source [116, 122, 100, 97, 116, 97] then
    .tzdata source name
  else
    loadTzinfoFromDirOrZip source name

theorem loadTzinfoFromDirOrZip_empty (name : List Nat) :
    loadTzinfoFromDirOrZip [] name = .file name := by
  simp [loadTzinfoFromDirOrZip]

theorem loadTzinfoFromDirOrZip_bareSuffix (name : List Nat) :
    loadTzinfoFromDirOrZip [46, 122, 105, 112] name = .file ([46, 122, 105, 112, 47] ++ name) := by
  simp [loadTzinfoFromDirOrZip]

theorem loadTzinfo_bareSuffix (name : List Nat) :
    loadTzinfo name [116, 122, 100, 97, 116, 97] =
      .tzdata [116, 122, 100, 97, 116, 97] name := by
  simp [loadTzinfo, endsWith]

theorem loadTzinfo_short (name source : List Nat) (short : source.length < 6) :
    loadTzinfo name source = loadTzinfoFromDirOrZip source name := by
  simp [loadTzinfo, show ¬ source.length ≥ 6 by omega]

end GoLean.Time
