import GoLean.Archive.Tar.GNUSparseMap0x1

namespace GoLean.Archive.Tar

private def scan (data : List Nat) (need seen consumed : Nat) :
    Nat → Except String Nat × Nat
  | 0 => (.error "too long", consumed)
  | fuel + 1 =>
    if seen ≥ need then (.ok consumed, consumed)
    else if consumed == 1048576 then (.error "too long", consumed)
    else if data.length < 512 then (.error "unexpected EOF", consumed + data.length)
    else
      let block := data.take 512
      scan (data.drop 512) need (seen + block.count 10) (consumed + 512) fuel

private def text (bytes : List Nat) : String :=
  String.fromUTF8! ⟨(bytes.map UInt8.ofNat).toArray⟩

private def tokens (bytes : List Nat) (count : Nat) : List String :=
  ((text bytes).splitOn "\n").take count

/-- Go 1.27.0, src/archive/tar/reader.go:537–603.
The finite source returns EOF, and the result includes the raw cursor. -/
def readGNUSparseMap1x0 (width : Nat) (input : List Nat) :
    Except String (List SparseEntry) × Nat :=
  match scan input 1 0 0 2049 with
  | (.error err, offset) => (.error err, offset)
  | (.ok offset, _) =>
    let count := (tokens (input.take offset) 1).headD ""
    match sparseMapDecimal width count with
    | none => (.error "header", offset)
    | some n =>
      if n < 0 || (BitVec.ofInt width (2 * n)).toInt < n then (.error "header", offset)
      else
        match scan input (1 + 2 * n.toNat) 0 0 2049 with
        | (.error err, consumed) => (.error err, consumed)
        | (.ok consumed, _) => (sparseMapEntries ((tokens (input.take consumed) (1 + 2 * n.toNat)).drop 1) 0, consumed)

structure SparsePAX where
  major : String
  minor : String
  name : String
  size : String
  realSize : String
  count : String
  map : String

structure SparseHeader where
  name : String
  size : Int
  format : Nat

/-- Go 1.27.0, src/archive/tar/reader.go:220–258. -/
def readGNUSparsePAXHeaders (width : Nat) (pax : SparsePAX) (header : SparseHeader) (input : List Nat) :
    Except String (Option (List SparseEntry)) × Nat × SparseHeader :=
  let v1 := pax.major == "1" && pax.minor == "0"
  let v0 := (pax.major == "0" && (pax.minor == "0" || pax.minor == "1")) ||
    (pax.major.isEmpty && pax.minor.isEmpty && !pax.map.isEmpty)
  if !v0 && !v1 then (.ok none, 0, header)
  else
    let header := { header with
      format := header.format &&& 4
      name := if pax.name.isEmpty then header.name else pax.name }
    let size := if pax.size.isEmpty then pax.realSize else pax.size
    let parsed := if size.isEmpty then some header.size else sparseMapDecimal 64 size
    match parsed with
    | none => (.error "header", 0, header)
    | some size =>
      let header := {header with size}
      if v1 then
        let (result, consumed) := readGNUSparseMap1x0 width input
        (result.map some, consumed, header)
      else ((readGNUSparseMap0x1 width pax.count pax.map).map some, 0, header)

theorem readGNUSparseMap1x0_empty (width : Nat) :
    readGNUSparseMap1x0 width [] = (.error "unexpected EOF", 0) := rfl

theorem readGNUSparsePAXHeaders_unknown (width : Nat) (pax : SparsePAX)
    (header : SparseHeader) (input : List Nat) (major : pax.major = "2") :
    readGNUSparsePAXHeaders width pax header input = (.ok none, 0, header) := by
  simp [readGNUSparsePAXHeaders, major]

end GoLean.Archive.Tar
