import GoLean.Archive.Tar.BlockViews
import GoLean.Archive.Tar.NumericFields

namespace GoLean.Archive.Tar

/-- Go 1.27.0, archive/tar/writer.go:454–470. Operates on pathname bytes. -/
def splitUSTARPath (bytes : List Nat) : Option (List Nat × List Nat) :=
  let len := bytes.length
  if len ≤ 100 || !bytes.all (fun byte => byte != 0 && byte < 128) then none else
    let limit := if len > 156 then 156 else if bytes.getLast? == some 47 then len - 1 else len
    let leading := bytes.take limit
    let last := leading.reverse.dropWhile (· != 47)
    if last.isEmpty then none else
      let i := last.length - 1
      if i == 0 || i > 155 || len - i - 1 > 100 || len - i - 1 == 0 then none
      else some (bytes.take i, bytes.drop (i+1))

inductive V7Value
  | text (data : List Nat)
  | number (value : Int)

structure V7Call where
  offset : Nat
  width : Nat
  value : V7Value

structure V7Result where
  bytes : List Nat
  calls : List V7Call
  failed : Bool
  panicked : Bool

private def place (bytes : List Nat) (offset : Nat) (data : List Nat) : List Nat :=
  bytes.take offset ++ data ++ bytes.drop (offset + data.length)

/-- Go 1.27.0, archive/tar/writer.go:323–347. Models the callback stream
with a marker formatter or the ordinary field formatters. A callback can
panic before its write. The first marked callback changes the live Mode
and ModTime; only Mode changes a later callback argument. -/
def writerTemplateV7Plus (name link : List Nat) (mode uid gid size mtime devMajor devMinor : Int)
    (flag : Nat) (marker : Bool) (panicAt : Nat) : V7Result := Id.run do
  let fields : List V7Call := [
    ⟨0, 100, .text name⟩, ⟨157, 100, .text link⟩,
    ⟨100, 8, .number (if marker then mode + 23 else mode)⟩, ⟨108, 8, .number uid⟩,
    ⟨116, 8, .number gid⟩, ⟨124, 12, .number size⟩, ⟨136, 12, .number mtime⟩,
    ⟨265, 32, .text [111, 119, 110, 101, 114]⟩, ⟨297, 32, .text [103, 114, 111, 117, 112]⟩,
    ⟨329, 8, .number devMajor⟩, ⟨337, 8, .number devMinor⟩]
  let mut result : V7Result := ⟨(List.replicate 512 0).set 156 flag, [], false, false⟩
  for call in fields do
    result := {result with calls := result.calls ++ [call]}
    let idx := result.calls.length
    if idx == panicAt then return {result with panicked := true}
    let buffer := List.replicate call.width 0
    let (data, error) :=
      if marker then ((buffer.set 0 idx).set (call.width - 1) (255 - idx), false) else
        match call.value with
        | .text data =>
          let formatted := formatStringField buffer data 0
          (formatted.bytes, formatted.errorState != 0)
        | .number n =>
          let formatted := formatOctal 64 call.width n
          (formatted.bytes, formatted.tooLong)
    result := {result with bytes := place result.bytes call.offset data, failed := result.failed || error}
  return result

theorem splitUSTARPath_short (bytes : List Nat) (h : bytes.length ≤ 100) :
    splitUSTARPath bytes = none := by simp [splitUSTARPath, h]

theorem writerTemplateV7Plus_first_panic (name link : List Nat) (flag : Nat) :
    (writerTemplateV7Plus name link 0 0 0 0 0 0 0 flag false 1).panicked = true := rfl

end GoLean.Archive.Tar
