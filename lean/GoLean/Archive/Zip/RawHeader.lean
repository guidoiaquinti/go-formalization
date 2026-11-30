namespace GoLean.Archive.Zip

-- Go 1.27.0 src/archive/zip/writer.go:272–283, 407–493 and 501–530.
structure LocalHeader where
  nameLength : Nat
  extraLength : Nat
  version : Nat
  flags : Nat
  method : Nat
  modifiedTime : Nat
  modifiedDate : Nat
  crc : Nat
  compressed : Nat
  uncompressed : Nat

structure LocalWrite where
  stage : Nat
  length : Nat
  bytes : List Nat

structure LocalHeaderResult where
  status : Nat
  calls : List LocalWrite

private def packLE (width value : Nat) : List Nat :=
  (List.range width).map (fun i => value / (256 ^ i) % 256)

private def words (width : Nat) (fields : List Nat) : List Nat :=
  fields.flatMap (packLE width)

-- Name and extra writes carry their input bytes unchanged. The model
-- records their lengths and stores the constructed bytes for other writes.
def writeLocalHeader (h : LocalHeader) (raw : Bool) (failAt : Nat) : LocalHeaderResult :=
  if h.nameLength > 65535 then ⟨1, []⟩
  else if h.extraLength > 65535 then ⟨2, []⟩
  else
    let known := raw && h.flags / 8 % 2 == 0
    let wide := known && (h.compressed > 0xffffffff || h.uncompressed > 0xffffffff)
    let zip64 := if wide then words 2 [1, 16] ++ words 8 [h.uncompressed, h.compressed] else []
    let version := if wide then max h.version 45 else h.version
    let crc := if known then h.crc else 0
    let sizes :=
      if wide then [0xffffffff, 0xffffffff]
      else if known then [h.compressed, h.uncompressed] else [0, 0]
    let fixed := packLE 4 0x04034b50 ++
      words 2 [version, h.flags, h.method, h.modifiedTime, h.modifiedDate] ++
      words 4 (crc :: sizes) ++ words 2 [h.nameLength, h.extraLength + zip64.length]
    let calls : List LocalWrite := [
      ⟨1, 30, fixed⟩, ⟨2, h.nameLength, []⟩, ⟨3, h.extraLength, []⟩, ⟨4, zip64.length, zip64⟩]
    if 0 < failAt && failAt ≤ 4 then ⟨3, calls.take failAt⟩ else ⟨0, calls⟩

structure RawPreparation where
  status : Nat
  previous : Nat
  closes : Nat

-- previous: 0 absent, 1 already closed, 2 live and successful,
-- 3 live and fails. A closure attempt marks the writer closed first.
def prepareRawHeader (previous : Nat) (duplicate : Bool) : RawPreparation :=
  let closes := if previous ≥ 2 then 1 else 0
  let next := if closes == 1 then 1 else previous
  if previous == 3 then ⟨4, next, closes⟩
  else if duplicate then ⟨5, next, closes⟩
  else ⟨0, next, closes⟩

structure CreateRawResult where
  prepared : RawPreparation
  writes : LocalHeaderResult
  updatedSizes : Option (Nat × Nat)
  appended : Bool
  writer : Nat

def createRaw (header : LocalHeader) (directory : Bool) (previous : Nat) (duplicate : Bool)
    (failAt : Nat) : CreateRawResult :=
  let prepared := prepareRawHeader previous duplicate
  if prepared.status != 0 then ⟨prepared, ⟨prepared.status, []⟩, none, false, 0⟩
  else
    let writes := writeLocalHeader header true failAt
    ⟨prepared, writes,
      some (min header.compressed 0xffffffff, min header.uncompressed 0xffffffff),
      true, if writes.status != 0 then 0 else if directory then 1 else 2⟩

theorem writeLocalHeader_checksNameFirst (h : LocalHeader) (raw : Bool) (stage : Nat)
    (longName : h.nameLength > 65535) :
    (writeLocalHeader h raw stage).status = 1 ∧ (writeLocalHeader h raw stage).calls = [] := by
  simp [writeLocalHeader, longName]

theorem prepareRawHeader_closeBeforeDuplicate :
    (prepareRawHeader 3 true).status = 4 ∧ (prepareRawHeader 3 true).previous = 1 :=
  ⟨rfl, rfl⟩

theorem createRaw_appendsBeforeValidation (h : LocalHeader) (directory : Bool) (failAt : Nat)
    (longName : h.nameLength > 65535) :
    (createRaw h directory 0 false failAt).appended = true ∧
      (createRaw h directory 0 false failAt).writes.status = 1 := by
  simp [createRaw, prepareRawHeader, writeLocalHeader, longName]

end GoLean.Archive.Zip
