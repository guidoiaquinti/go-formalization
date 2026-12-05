import GoLean.Archive.Tar.BlockFormat
import GoLean.Archive.Tar.BlockViews

namespace GoLean.Archive.Tar

structure ReadHeaderFields where
  name : List Nat
  link : List Nat
  flag : Nat
  size : Int
  mode : Int
  uid : Int
  gid : Int
  mtime : Int
  format : Nat
  user : List Nat := []
  group : List Nat := []
  major : Int := 0
  minor : Int := 0
  access : Option Int := none
  change : Option Int := none

private def field (buf : List Nat) (i n : Nat) : List Nat := (buf.drop i).take n

private def decodeHeader (buf : List Nat) (kind : Nat) : Option ReadHeaderFields := do
  let number := fun i n => parseNumeric (field buf i n)
  let string := fun i n => parseString (field buf i n)
  let flag := buf[156]!
  let header : ReadHeaderFields := {
    name := string 0 100, link := string 157 100, flag, size := ← number 124 12,
    mode := ← number 100 8, uid := ← number 108 8, gid := ← number 116 8,
    mtime := ← number 136 12, format := 0
  }
  if kind == 1 then return header
  let major ← number 329 8
  let minor ← number 337 8
  let header := { header with user := string 265 32, group := string 297 32, major, minor }

  if kind == 6 then
    let leading :=  string 345 155
    let name := if leading.isEmpty then header.name else leading ++ [47] ++ header.name
    let terminated := [135, 107, 115, 123, 147, 336, 344].all fun i => buf[i]! == 0
    return {header with name, format := if terminated && buf.all (· < 128) then kind else 0}
  if kind == 8 then
    let readTime := fun i => if buf[i]! == 0 then some none else (number i 12).map some
    return {header with format := kind, access := ← readTime 345, change := ← readTime 357}
  none

structure HeaderReadResult where
  consumed : Nat
  buffer : List Nat
  status : String
  value : Option ReadHeaderFields

private def fillBlock (stream old : List Nat) (pos : Nat) (fault : Option Nat) :
    Nat × List Nat × String :=
  let finish := min (pos + 512) stream.length
  let reached := if let some atOffset := fault then min finish (max pos atOffset) else finish
  let count := reached - pos
  let buf := ((stream.drop pos).take count) ++ old.drop count
  let status := if count == 512 then "ok"
    else if reached < stream.length then "source"
    else if count == 0 then "eof"
    else "unexpected"
  (reached, buf, status)

/-- Go 1.27.0 archive/tar/reader.go:356–456 on bounded V7/USTAR/GNU headers
with canonical field encodings and a nonseeking source. -/
def readerReadHeader (stream old : List Nat) (fault : Option Nat) : HeaderReadResult :=
  let (position, buffer, status) := fillBlock stream old 0 fault
  if status != "ok" then ⟨position, buffer, status, none⟩
  else if buffer.all (· == 0) then
    let (endOffset, second, result) := fillBlock stream buffer position fault
    let status := if result != "ok" then result else if second.all (· == 0) then "eof" else "header"
    ⟨endOffset, second, status, none⟩
  else
    let kind := blockGetFormat buffer
    if kind == 0 then ⟨position, buffer, "header", none⟩
    else match decodeHeader buffer kind with
      | none => ⟨position, buffer, "header", none⟩
      | some header => ⟨position, buffer, "ok", some header⟩

theorem readerReadHeader_empty (old : List Nat) :
    readerReadHeader [] old none = ⟨0, old, "eof", none⟩ := rfl

end GoLean.Archive.Tar
