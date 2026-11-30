namespace GoLean.Time

structure DataReader where
  remaining : Option (List Nat)
  failed : Bool

def dataRead (r : DataReader) (count : Int) : Option (Option (List Nat) × DataReader) :=
  if count < 0 then none
  else
    let size := count.toNat
    let raw := r.remaining.getD []
    if size > raw.length then some (none, ⟨none,true⟩)
    else some (r.remaining.map (·.take size), {r with remaining := r.remaining.map (·.drop size)})

def dataRest (r : DataReader) : Option (List Nat) × DataReader :=
  (r.remaining,{r with remaining := none})

private def foldBytes (bytes : List Nat) : Nat := bytes.foldl (fun n b => n*256+b) 0

private def readNumber (r : DataReader) (n : Nat) : Option Nat × DataReader :=
  let (bytes,state) := (dataRead r n).getD (none,r)
  (bytes.filter (·.length == n) |>.map foldBytes,state)

def dataBig4 (r : DataReader) : Option Nat × DataReader := readNumber r 4

def dataBig8 (r : DataReader) : Option Nat × DataReader :=
  let (hi,next) := dataBig4 r
  let (lo,endState) := dataBig4 next
  (do let a ← hi; let b ← lo; some (a*4294967296+b), endState)

def dataByte (r : DataReader) : Option Nat × DataReader := readNumber r 1

def getLittle2 (raw : List Nat) : Nat :=
  if raw.length < 2 then 0 else foldBytes ((raw.take 2).reverse)

def getLittle4 (width : Nat) (raw : List Nat) : Int :=
  if raw.length < 4 then 0
  else (BitVec.ofNat width (foldBytes ((raw.take 4).reverse))).toInt

def byteString (raw : List Nat) : List Nat := raw.takeWhile (· != 0)

private def ascii (s : String) := s.toUTF8.data.toList.map UInt8.toNat

def fileSizeError (filename : List Nat) : List Nat :=
  ascii "time: file " ++ filename ++ ascii " is too large"

theorem dataRead_negative (r : DataReader) : dataRead r (-1) = none := rfl
theorem dataRest_empty : (dataRest ⟨some [],true⟩).1 = some [] := rfl
theorem dataBig4_order : (dataBig4 ⟨some [1,2,3,4],false⟩).1 = some 16909060 := rfl
theorem dataBig8_short : (dataBig8 ⟨some [1,2,3,4],false⟩).2.failed = true := rfl
theorem dataByte_keepsFailure : (dataByte ⟨some [255],true⟩).2.failed = true := rfl
theorem getLittle2_order : getLittle2 [1,2] = 513 := rfl
theorem getLittle4_signed : getLittle4 32 [0,0,0,128] = -2147483648 := by decide
theorem byteString_firstNUL : byteString [255,0,1] = [255] := rfl
theorem fileSizeError_empty : fileSizeError [] = ascii "time: file  is too large" := rfl

end GoLean.Time
