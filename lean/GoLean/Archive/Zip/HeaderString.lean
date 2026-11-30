import GoLean.Archive.Zip.HeaderInfo
import GoLean.Archive.Zip.DOSTime

namespace GoLean.Archive.Zip

private def modeText (mode : BitVec 32) : List Char :=
  let typeChars := ("dalTLDpSugct?".toList.zipIdx).filterMap fun (ch, i) =>
    if mode.getLsbD (31 - i) then some ch else none
  let permissions := ("rwxrwxrwx".toList.zipIdx).map fun (ch, i) =>
    if mode.getLsbD (8 - i) then ch else '-'
  (if typeChars.isEmpty then ['-'] else typeChars) ++ permissions

private def padded (value : Int) (width : Nat) : String :=
  let digits := toString value.natAbs
  (if value < 0 then "-" else "") ++ String.ofList (List.replicate (width - digits.length) '0') ++ digits

private def dateText (clock : CivilClock) : String :=
  s!"{padded clock.year 4}-{padded clock.month 2}-{padded clock.day 2} {padded clock.hour 2}:{padded clock.minute 2}:{padded clock.second 2}"

/-- The UTC civil clock projects the result of headerFileInfo.ModTime.
    FormatFileInfo preserves the adapter's basename bytes. -/
def headerFileInfoString (name : List Nat) (legacy : BitVec 32) (wide : BitVec 64)
    (creator : BitVec 16) (attrs : BitVec 32) (clock : CivilClock) : List Nat :=
  let mode := modeText (headerInfoMode creator attrs name)
  let rest := s!" {headerInfoSize legacy wide} {dateText clock} "
  (mode ++ rest.toList).map Char.toNat ++ headerInfoName name ++
    (if headerInfoIsDir creator attrs name then [47] else [])

theorem headerFileInfoString_directory :
    (headerFileInfoString [97, 47] 0 0 0 0 ⟨1970, 1, 1, 0, 0, 0⟩).getLast? = some 47 := rfl

end GoLean.Archive.Zip
