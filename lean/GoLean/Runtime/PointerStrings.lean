import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Runtime.PointerStrings

-- Go 1.27.0 src/runtime/string.go:358–401 and 488–568.
private def terminated (source : Option (List Nat)) : List Nat :=
  source.getD [] |>.takeWhile (· != 0)

def findnull (source : Option (List Nat)) : Nat := (terminated source).length

def findnullw (source : Option (List Nat)) : Nat := (terminated source).length

def gostring (source : Option (List Nat)) : List Nat := terminated source

def internal_syscall_gostring (source : Option (List Nat)) : List Nat := gostring source

def gostringnocopy (source : Option (List Nat)) : List Nat × Bool :=
  let bytes := terminated source
  (bytes, !bytes.isEmpty)

def gostringn (source : List Nat) (length : Nat) : List Nat := source.take length

def gobytes (source : List Nat) (length : Int) : Option (List Nat) :=
  if length < 0 then none else some (source.take length.toNat)

def gostringw (source : List Nat) : List Nat :=
  (terminated (some source)).flatMap (fun unit => GoLean.Unicode.Utf8.appendRune [] (Int.ofNat unit))

theorem findnull_nil : findnull none = 0 := rfl
theorem findnullw_nil : findnullw none = 0 := rfl
theorem gostring_nil : gostring none = [] := rfl
theorem internal_syscall_gostring_delegates (source : Option (List Nat)) :
    internal_syscall_gostring source = gostring source := rfl
theorem gostringnocopy_nonempty (byte : Nat) (tail : List Nat) (nonzero : byte ≠ 0) :
    (gostringnocopy (some (byte :: tail))).2 = true := by
  simp [gostringnocopy, terminated, nonzero]
theorem gostringn_zero (source : List Nat) : gostringn source 0 = [] := rfl
theorem gobytes_negative (source : List Nat) (n : Int) (negative : n < 0) :
    gobytes source n = none := by simp [gobytes, negative]
theorem gostringw_surrogate : gostringw [0xd800, 0] = [239, 191, 189] := rfl

end GoLean.Runtime.PointerStrings
