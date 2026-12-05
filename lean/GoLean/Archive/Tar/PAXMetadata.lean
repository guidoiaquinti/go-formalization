import GoLean.Archive.Tar.PAXText

namespace GoLean.Archive.Tar

abbrev PAXMap := List (String × String)

private def set (xs : PAXMap) (key value : String) : PAXMap :=
  (key, value) :: xs.filter (fun entry => entry.1 != key)

private def parseRecords : Nat → String → PAXMap → Except String PAXMap
  | 0, text, records => if text.isEmpty then .ok records else .error "header"
  | fuel+1, text, records =>
    if text.isEmpty then .ok records else
      match parsePAXRecord text with
      | none => .error "header"
      | some (key, value, tail) => parseRecords fuel tail (set records key value)

/-- Go 1.27.0, archive/tar/reader.go:309–346. Bounded ordinary records
without GNU sparse keys. A source error takes precedence over parsing. -/
def parsePAX (source : Except String String) : Except String PAXMap := do
  let body ← source
  parseRecords body.utf8ByteSize body []

structure PAXHeader where
  name : String := "base"
  link : String := "anchor"
  uname : String := "owner"
  gname : String := "group"
  uid : Int := 11
  gid : Int := 22
  size : Int := 33
  atime : Option (Int × Int) := some (44, 0)
  mtime : Option (Int × Int) := some (55, 0)
  ctime : Option (Int × Int) := some (66, 0)
  xattrs : Option PAXMap := none
  records : PAXMap := [("old", "kept")]

private def readInt (text : String) : Option Int :=
  if text.startsWith "+" then (String.ofList (text.toList.drop 1)).toInt? else text.toInt?

/-- Go 1.27.0, archive/tar/reader.go:262–305. With valid updates the
order is immaterial. Error profiles contain exactly one offending record,
so observable partial changes are deterministic across Go map orders. -/
def mergePAX (initial : PAXHeader) (updates : PAXMap) : String × PAXHeader := Id.run do
  let mut h := initial
  for (key, value) in updates do
    if value.isEmpty then continue
    match key with
    | "path" => h := { h with name := value }
    | "linkpath" => h := { h with link := value }
    | "uname" => h := { h with uname := value }
    | "gname" => h := { h with gname := value }
    | "uid" | "gid" | "size" =>
      let n := readInt value
      let i := n.getD 0
      h := if key == "uid" then { h with uid := i }
        else if key == "gid" then { h with gid := i } else { h with size := i }
      if n.isNone then return ("header", h)
    | "atime" | "mtime" | "ctime" =>
      let t := parsePAXTime value
      h := if key == "atime" then { h with atime := t }
        else if key == "mtime" then { h with mtime := t } else { h with ctime := t }
      if t.isNone then return ("header", h)
    | _ =>
      let prefixLength := "SCHILY.xattr.".length
      if key.startsWith "SCHILY.xattr." then
        let key := String.ofList (key.toList.drop prefixLength)
        h := { h with xattrs := some (set (h.xattrs.getD []) key value) }
  return ("ok", {h with records := updates})

theorem parsePAX_source (err : String) : parsePAX (.error err) = .error err := rfl
theorem mergePAX_empty (h : PAXHeader) : mergePAX h [] = ("ok", {h with records := []}) := rfl

end GoLean.Archive.Tar
