import GoLean.Crypto.Des.KsRotate
import GoLean.Crypto.Des.PermuteBlock
import GoLean.Crypto.Des.Unpack

namespace GoLean.Crypto.Des

private def pc1 : List (BitVec 8) :=
  [7, 15, 23, 31, 39, 47, 55, 63, 6, 14, 22, 30, 38, 46, 54, 62,
   5, 13, 21, 29, 37, 45, 53, 61, 4, 12, 20, 28, 1, 9, 17, 25,
   33, 41, 49, 57, 2, 10, 18, 26, 34, 42, 50, 58, 3, 11, 19, 27,
   35, 43, 51, 59, 36, 44, 52, 60]

private def pc2 : List (BitVec 8) :=
  [42, 39, 45, 32, 55, 51, 53, 28, 41, 50, 35, 46, 33, 37, 44, 52,
   30, 48, 40, 49, 29, 36, 43, 54, 15, 4, 25, 19, 9, 1, 26, 16,
   5, 11, 23, 8, 12, 7, 17, 0, 22, 3, 10, 14, 6, 20, 27, 24]

/-- Go 1.27.0 crypto/des/block.go:217–235 and const.go's PC1 and PC2 tables.
Models the receiver's subkey overwrite, with none representing the short
slice panic. The one-time Feistel table initialization is outside this model. -/
def generateSubkeys (keyBytes : List (BitVec 8)) : Option (List (BitVec 64)) := do
  if keyBytes.length < 8 then none
  else
    let key := (keyBytes.take 8).foldl (fun (acc : BitVec 64) b => (acc <<< 8) ||| b.setWidth 64) 0
    let selected := permuteBlock key pc1
    let left := ksRotate ((selected >>> 28).setWidth 32)
    let right := ksRotate (((selected <<< 4).setWidth 32) >>> 4)
    return List.zipWith (fun (a b : BitVec 32) =>
      let combined : BitVec 64 := (a.setWidth 64 <<< 28) ||| b.setWidth 64
      unpack (permuteBlock combined pc2)) left right

theorem generateSubkeys_short (keyBytes : List (BitVec 8)) (len : keyBytes.length < 8) :
    generateSubkeys keyBytes = none := by simp [generateSubkeys, len]

set_option maxRecDepth 4096 in
theorem generateSubkeys_first_round :
    (generateSubkeys [0x13, 0x34, 0x57, 0x79, 0x9b, 0xbc, 0xdf, 0xf1]).bind List.head? =
      some 0xb0efc772060bffc1 := by decide

end GoLean.Crypto.Des
