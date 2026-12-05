import GoLean.Archive.Tar.FileInfo

namespace GoLean.Archive.Tar

structure FileInfoTime where
  seconds : Int
  nanos : Nat
  offset : Int
  zero : Bool

/-- Direct headerFileInfo methods from Go 1.27.0, archive/tar/common.go:549–614.
Convert signed TAR mode to the same low uint32 bits as Go's fs.FileMode. -/
def headerFileInfoMode (mode : Int) (flag : Nat) : Nat :=
  (headerFileInfo ⟨"", 0, (mode % 4294967296).toNat, flag, 0⟩).mode

def headerFileInfoIsDir (mode : Int) (flag : Nat) : Bool :=
  headerFileInfoMode mode flag &&& 2^31 != 0

def headerFileInfoModTime (clock : FileInfoTime) : FileInfoTime := clock

def headerFileInfoSize (size : Int) : Int := size

def headerFileInfoSys (identity : Nat) : Nat := identity

private def cleanBase (name : String) : String :=
  let rooted := name.startsWith "/"
  let parts := (name.splitOn "/").foldl (fun (stack : List String) part =>
    if part == "" || part == "." then stack
    else if part == ".." then
      match stack with
      | [] => if rooted then [] else [".."]
      | first :: rest => if first == ".." then part :: stack else rest
    else part :: stack) []
  parts.head?.getD (if rooted then "/" else ".")

def headerFileInfoName (name : String) (isDir : Bool) : String :=
  if name.isEmpty then "." else if isDir then cleanBase name else (headerFileInfo ⟨name, 0, 0, 48, 0⟩).name

private def modeText (mode : Nat) : String :=
  let bits := BitVec.ofNat 32 mode
  let types := ("dalTLDpSugct?".toList.zipIdx).filterMap fun (c,i) =>
    if bits.getLsbD (31-i) then some c else none
  let permissions := ("rwxrwxrwx".toList.zipIdx).map fun (c,i) =>
    if bits.getLsbD (8-i) then c else '-'
  String.ofList ((if types.isEmpty then ['-'] else types) ++ permissions)

private def two (n : Int) : String := (if n < 10 then "0" else "") ++ toString n

private def timeText (t : FileInfoTime) : String :=
  if t.zero then "0001-01-01 00:00:00" else
    let seconds := t.seconds + t.offset
    let day := if seconds < 0 then "1969-12-31" else "1970-01-01"
    let seconds := seconds % 86400
    s!"{day} {two (seconds/3600)}:{two ((seconds/60)%60)}:{two (seconds%60)}"

def headerFileInfoString (name : String) (mode size : Int) (flag : Nat) (clock : FileInfoTime) : String :=
  let isDir := headerFileInfoIsDir mode flag
  s!"{modeText (headerFileInfoMode mode flag)} {headerFileInfoSize size} {timeText clock} {headerFileInfoName name isDir}{if isDir then "/" else ""}"

/-- Go 1.27.0, archive/tar/common.go:47–59. -/
def headerErrorError (reasons : List String) : String :=
  let lead := "archive/tar: cannot encode header"
  let reasons := reasons.filter (· != "")
  if reasons.isEmpty then lead else lead ++ ": " ++ String.intercalate "; and " reasons

theorem headerFileInfoIsDir_empty : headerFileInfoIsDir 0 48 = false := rfl
theorem headerFileInfoMode_empty : headerFileInfoMode 0 48 = 0 := rfl
theorem headerFileInfoModTime_exact (t : FileInfoTime) : headerFileInfoModTime t = t := rfl
theorem headerFileInfoSize_exact (s : Int) : headerFileInfoSize s = s := rfl
theorem headerFileInfoSys_exact (id : Nat) : headerFileInfoSys id = id := rfl
theorem headerFileInfoName_empty : headerFileInfoName "" false = "." := rfl
theorem headerFileInfoString_empty :
    headerFileInfoString "" 0 0 48 ⟨0,0,0,true⟩ = "---------- 0 0001-01-01 00:00:00 ." := by decide
theorem headerErrorError_empty : headerErrorError [] = "archive/tar: cannot encode header" := rfl

end GoLean.Archive.Tar
