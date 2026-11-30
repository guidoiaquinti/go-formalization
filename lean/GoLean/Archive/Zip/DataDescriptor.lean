namespace GoLean.Archive.Zip

-- Go 1.27.0, src/archive/zip/reader.go:505–542 and writer.go:672–700.
-- The read script delivers a finite byte prefix followed by a terminal error.
-- The write script records the complete argument and reports its terminal error.
inductive DescriptorStatus where
  | ok | eof | unexpectedEOF | injected | checksum

private def packLE (width value : Nat) : List Nat :=
  (List.range width).map (fun i => value / (256 ^ i) % 256)

private def unpackCRC (bytes : List Nat) : Nat :=
  let a := bytes.toArray
  a[0]! + a[1]! * 256 + a[2]! * 65536 + a[3]! * 16777216

private def descriptorSignature : Nat := 0x08074b50

private def shortStage (available : Nat) (terminal : DescriptorStatus) : DescriptorStatus :=
  match terminal with
  | .eof => if available == 0 then .eof else .unexpectedEOF
  | other => other

def readDataDescriptor (bytes : List Nat) (crc : Nat) (terminal : DescriptorStatus) :
    Nat × DescriptorStatus :=
  if bytes.length < 4 then (bytes.length, shortStage bytes.length terminal)
  else
    let signed := unpackCRC bytes == descriptorSignature
    let width := if signed then 16 else 12
    if bytes.length < width then (bytes.length, shortStage (bytes.length - 4) terminal)
    else (width, if unpackCRC (bytes.drop (if signed then 4 else 0)) == crc then .ok else .checksum)

def writeDataDescriptor (enabled : Bool) (crc compressed uncompressed largeCompressed largeUncompressed : Nat)
    (reportedError : Nat) : Option (List Nat) × Nat :=
  if !enabled then (none, 0)
  else
    let header := packLE 4 descriptorSignature ++ packLE 4 crc
    let sizes :=
      if largeCompressed > 0xffffffff || largeUncompressed > 0xffffffff then
        packLE 8 largeCompressed ++ packLE 8 largeUncompressed
      else packLE 4 compressed ++ packLE 4 uncompressed
    (some (header ++ sizes), reportedError)

theorem readDataDescriptor_empty (crc : Nat) :
    readDataDescriptor [] crc .eof = (0, .eof) := by
  simp [readDataDescriptor, shortStage]

theorem readDataDescriptor_unsignedAtLimit (tail : List Nat) (enough : 8 ≤ tail.length) :
    readDataDescriptor ([1, 0, 0, 0] ++ tail) 1 .injected = (12, .ok) := by
  simp [readDataDescriptor, unpackCRC, descriptorSignature, List.getElem_toArray]
  split <;> (try omega)
  next => split <;> (first | omega | rfl)

theorem writeDataDescriptor_disabled (crc compressed uncompressed largeCompressed largeUncompressed err : Nat) :
    writeDataDescriptor false crc compressed uncompressed largeCompressed largeUncompressed err = (none, 0) := by
  simp [writeDataDescriptor]

theorem writeDataDescriptor_forwards (crc compressed uncompressed largeCompressed largeUncompressed err : Nat) :
    (writeDataDescriptor true crc compressed uncompressed largeCompressed largeUncompressed err).2 = err := by
  simp [writeDataDescriptor]

theorem writeDataDescriptor_zip64Width (crc compressed uncompressed largeCompressed largeUncompressed err : Nat)
    (large : largeCompressed > 0xffffffff ∨ largeUncompressed > 0xffffffff) :
    ((writeDataDescriptor true crc compressed uncompressed largeCompressed largeUncompressed err).1.map
      List.length) = some 24 := by
  rcases large with first | second
  · simp [writeDataDescriptor, first, packLE]
  · simp [writeDataDescriptor, second, packLE]

end GoLean.Archive.Zip
