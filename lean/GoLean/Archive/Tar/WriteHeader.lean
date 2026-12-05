import GoLean.Archive.Tar.BlockFormat
import GoLean.Archive.Tar.SparseMetadata

namespace GoLean.Archive.Tar

structure WriteHeaderSpec where
  name : String
  flag : Nat
  format : Nat
  size : Int
  mode : Int
  uid : Int
  mtime : Int
  half : Bool
  access : Bool

private def headerOnly (flag : Nat) : Bool := [49, 50, 51, 52, 53, 54].contains flag

structure AllowedHeader where
  flags : Nat
  pax : List (String × String)
  status : String

/-- Go 1.27.0 archive/tar/common.go:344–537 for short ASCII names,
regular/header-only types, bounded numeric fields, and the sampled times. -/
def allowedFormats (width : Nat) (h : WriteHeaderSpec) : AllowedHeader := Id.run do
  if [48, 51, 52, 54].contains h.flag && h.name.endsWith "/" then
    return ⟨0, [], "slash"⟩
  if !headerOnly h.flag && h.size < 0 then return ⟨0, [], "size"⟩
  let mut ustar := true
  let mut pax := true
  let mut gnu := true
  let mut records := []
  for (value, size, key) in [(h.mode, 8, ""), (h.uid, 8, "uid"), (h.size, 12, "size")] do
    if !fitsInBase256 width size value then gnu := false
    if !fitsInOctal width size value then
      ustar := false
      if key.isEmpty then pax := false else records := records ++ [(key, toString value)]
  let fitsTime := fitsInOctal width 12 h.mtime
  let prefer := !fitsTime || h.half || h.access
  if !fitsTime || h.access then ustar := false
  if !fitsTime || h.half then
    records := records ++ [("mtime", s!"{h.mtime}{if h.half then ".5" else ""}")]
  if h.access then records := records ++ [("atime", "2")]
  let flags := (if ustar then 2 else 0) + (if pax then 4 else 0) + (if gnu then 8 else 0)
  let want := if !prefer && (h.format &&& 4) != 0 then h.format ||| 2 else h.format
  let flags := if want == 0 then flags else flags &&& want
  return ⟨flags, records, if flags == 0 then "format" else "ok"⟩

private def prepare (h : WriteHeaderSpec) : WriteHeaderSpec :=
  let flag := if h.flag == 0 then if h.name.endsWith "/" then 53 else 48 else h.flag
  if h.format == 0 then {h with flag, mtime := h.mtime + (if h.half then 1 else 0), half := false, access := false}
  else {h with flag}

private def place (bytes : List Nat) (offset : Nat) (contents : List Nat) : List Nat :=
  bytes.take offset ++ contents ++ bytes.drop (offset + contents.length)

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def blockFor (width selected : Nat) (h : WriteHeaderSpec) : List Nat := Id.run do
  let mut bytes := List.replicate 512 0
  let amount := fun n x => (if selected == 8 then formatNumeric width n x else formatOctal width n x).bytes
  for (atOffset, contents) in [(0, ascii h.name), (100, amount 8 h.mode), (108, amount 8 h.uid),
      (116, amount 8 0), (124, amount 12 h.size), (136, amount 12 h.mtime), (156, [h.flag]),
      (157, if h.flag == 49 || h.flag == 50 then ascii "link" else []),
      (329, amount 8 0), (337, amount 8 0)] do
    bytes := place bytes atOffset contents
  if selected == 8 && h.access then bytes := place bytes 345 (amount 12 2)
  return (blockSetFormat width bytes (BitVec.ofNat width selected)).getD []

structure HeaderSinkEvent where
  bytes : List Nat
  accepted : Nat

structure WriteHeaderResult where
  remaining : Nat
  padding : Nat
  sticky : String
  status : String
  current : Option WriteHeaderSpec
  events : List HeaderSinkEvent

/-- Go 1.27.0 archive/tar/writer.go:70–132, 234–402 for bounded direct USTAR
and GNU headers. The caller supplies an already-established regular file state. -/
def writerWriteHeader (width remaining padding failCall partialCount : Nat) (h : WriteHeaderSpec) :
    WriteHeaderResult := Id.run do
  if remaining > 0 then return ⟨remaining, padding, "ok", "missed", none, []⟩
  let pad := List.replicate padding 0
  if failCall == 1 then
    return ⟨0, padding, "sink", "sink", none, [⟨pad, min padding partialCount⟩]⟩
  let h := prepare h
  let events := [⟨pad, padding⟩]
  let allowed := allowedFormats width h
  if allowed.flags == 0 then return ⟨0, 0, "ok", allowed.status, some h, events⟩
  if failCall == 2 then return ⟨0, 0, "sink", "sink", some h, events ++ [⟨[], 0⟩]⟩
  let selected := if (allowed.flags &&& 2) != 0 then 2 else if (allowed.flags &&& 4) != 0 then 4 else 8
  let block := blockFor width selected h
  let events := events ++ [⟨[], 0⟩, ⟨block, if failCall == 3 then min 512 partialCount else 512⟩]
  if failCall == 3 then return ⟨0, 0, "sink", "sink", some h, events⟩
  let remaining := if headerOnly h.flag then 0 else h.size.toNat
  return ⟨remaining, (blockPadding remaining).toNat, "ok", "ok", some h, events⟩

theorem allowedFormats_negative_size (name : String) (clean : name.endsWith "/" = false) :
    (allowedFormats 64 ⟨name, 48, 0, -1, 0, 0, 0, false, false⟩).status = "size" := by
  simp [allowedFormats, headerOnly, clean]
theorem writerWriteHeader_incomplete (width remaining padding failCall partialCount : Nat)
    (h : WriteHeaderSpec) (pending : remaining > 0) :
    writerWriteHeader width remaining padding failCall partialCount h =
      ⟨remaining, padding, "ok", "missed", none, []⟩ := by
  simp [writerWriteHeader, pending]

end GoLean.Archive.Tar
