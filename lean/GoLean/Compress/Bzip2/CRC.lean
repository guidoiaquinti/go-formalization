namespace GoLean.Compress.Bzip2

private def crcShift (word : BitVec 32) : BitVec 32 :=
  if word.getMsbD 0 then (word <<< 1) ^^^ 0x04c11db7 else word <<< 1

/-- Go 1.27.0, src/compress/bzip2/bzip2.go:477–490. -/
def initCRC : Array (BitVec 32) :=
  (List.range 256 |>.map (fun i =>
    (List.range 8).foldl (fun word _ => crcShift word) (BitVec.ofNat 32 i <<< 24))).toArray

/-- Go 1.27.0, src/compress/bzip2/bzip2.go:492–500. -/
def updateCRC (initial : BitVec 32) (bytes : List (BitVec 8)) : BitVec 32 :=
  ~~~(bytes.foldl (fun crc byte =>
    let index := ((crc >>> 24).toNat ^^^ byte.toNat)
    initCRC[index]! ^^^ (crc <<< 8)) (~~~initial))

theorem initCRC_size : initCRC.size = 256 := by simp [initCRC]

theorem updateCRC_empty (initial : BitVec 32) : updateCRC initial [] = initial := by
  simp [updateCRC]

end GoLean.Compress.Bzip2
