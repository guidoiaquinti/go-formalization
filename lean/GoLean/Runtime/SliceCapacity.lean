namespace GoLean.Runtime.SliceCapacity

-- Go 1.27.0 internal/runtime/gc/sizeclasses.go:98–102.
private def classToSize : Array Nat :=
  #[0, 8, 16, 24, 32, 48, 64, 80, 96, 112, 128, 144, 160, 176, 192, 208, 224, 240, 256, 288, 320, 352,
    384, 416, 448, 480, 512, 576, 640, 704, 768, 896, 1024, 1152, 1280, 1408, 1536, 1792, 2048, 2304,
    2688, 3072, 3200, 3456, 4096, 4864, 5376, 6144, 6528, 6784, 6912, 8192, 9472, 9728, 10240, 10880,
    12288, 13568, 14336, 16384, 18432, 19072, 20480, 21760, 24576, 27264, 28672, 32768]

private def sizeToClass8 : Array Nat :=
  #[0, 1, 2, 3, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13, 14, 14, 15, 15, 16,
    16, 17, 17, 18, 18, 19, 19, 19, 19, 20, 20, 20, 20, 21, 21, 21, 21, 22, 22, 22, 22, 23, 23, 23,
    23, 24, 24, 24, 24, 25, 25, 25, 25, 26, 26, 26, 26, 27, 27, 27, 27, 27, 27, 27, 27, 28, 28, 28,
    28, 28, 28, 28, 28, 29, 29, 29, 29, 29, 29, 29, 29, 30, 30, 30, 30, 30, 30, 30, 30, 31, 31, 31,
    31, 31, 31, 31, 31, 31, 31, 31, 31, 31, 31, 31, 31, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32, 32,
    32, 32, 32, 32, 32]

private def sizeToClass128 : Array Nat :=
  #[32, 33, 34, 35, 36, 37, 37, 38, 38, 39, 39, 40, 40, 40, 41, 41, 41, 42, 43, 43, 44, 44, 44, 44,
    44, 45, 45, 45, 45, 45, 45, 46, 46, 46, 46, 47, 47, 47, 47, 47, 47, 48, 48, 48, 49, 49, 50, 51,
    51, 51, 51, 51, 51, 51, 51, 51, 51, 52, 52, 52, 52, 52, 52, 52, 52, 52, 52, 53, 53, 54, 54, 54,
    54, 55, 55, 55, 55, 55, 56, 56, 56, 56, 56, 56, 56, 56, 56, 56, 56, 57, 57, 57, 57, 57, 57, 57,
    57, 57, 57, 58, 58, 58, 58, 58, 58, 59, 59, 59, 59, 59, 59, 59, 59, 59, 59, 59, 59, 59, 59, 59,
    59, 60, 60, 60, 60, 60, 60, 60, 60, 60, 60, 60, 60, 60, 60, 60, 60, 61, 61, 61, 61, 61, 62, 62,
    62, 62, 62, 62, 62, 62, 62, 62, 62, 63, 63, 63, 63, 63, 63, 63, 63, 63, 63, 64, 64, 64, 64, 64,
    64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 65, 65, 65, 65, 65, 65, 65,
    65, 65, 65, 65, 65, 65, 65, 65, 65, 65, 65, 65, 65, 65, 66, 66, 66, 66, 66, 66, 66, 66, 66, 66,
    66, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67, 67,
    67, 67, 67, 67, 67, 67, 67, 67, 67]

private def wordModulus : Nat := 2 ^ 64

private def ceilDiv (n d : Nat) : Nat := ((n + d - 1) % wordModulus) / d

/-- Go 1.27.0 runtime/msize.go:16–36 on a 64-bit runtime. -/
def roundupsize (size : Nat) (noscan : Bool) : Nat :=
  if size ≤ 32768 - 8 then
    let header := if !noscan && size > 512 then 8 else 0
    let request := size + header
    let sizeClass := if request ≤ 1024 - 8 then sizeToClass8[ceilDiv request 8]!
                     else sizeToClass128[ceilDiv ((request + wordModulus - 1024) % wordModulus) 128]!
    classToSize[sizeClass]! - header
  else
    let request := (size + 8191) % wordModulus
    if request < size then size else request / 8192 * 8192

theorem roundupsize_overflow (size : Nat) (large : 32760 < size)
    (wrapped : (size + 8191) % wordModulus < size) :
    roundupsize size false = size ∧ roundupsize size true = size := by
  simp [roundupsize, Nat.not_le.mpr large, wrapped]

private def signedWord (x : Int) : Int :=
  let unsigned := x % (Int.ofNat wordModulus)
  if unsigned ≥ Int.ofNat (2 ^ 63) then unsigned - Int.ofNat wordModulus else unsigned

private def unsignedWord (x : Int) : Int := x % (Int.ofNat wordModulus)

private def smoothGrow (newLen : Int) : Nat → Int → Option Int
  | 0, _ => none
  | fuel + 1, capacity =>
    let next := signedWord (capacity + signedWord (capacity + 3 * 256) / 4)
    if unsignedWord next ≥ unsignedWord newLen then
      some (if next ≤ 0 then newLen else next)
    else smoothGrow newLen fuel next

/-- Go 1.27.0 runtime/slice.go:326–358, signed 64-bit growth requests.
    The loop budget exceeds the number of successful growth steps in the replay. -/
def nextslicecap (newLen oldCap : Int) : Option Int :=
  let doubleCap := signedWord (oldCap + oldCap)
  if newLen > doubleCap then some newLen
  else if oldCap < 256 then some doubleCap
  else smoothGrow newLen 256 oldCap

theorem nextslicecap_direct (newLen oldCap : Int)
    (large : signedWord (oldCap + oldCap) < newLen) :
    nextslicecap newLen oldCap = some newLen := by simp [nextslicecap, large]

end GoLean.Runtime.SliceCapacity
