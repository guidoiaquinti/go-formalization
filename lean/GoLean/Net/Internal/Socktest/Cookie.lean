import Std

namespace GoLean.Net.Internal.Socktest

/-- Go 1.27.0, src/net/internal/socktest/switch.go, lines 57–66.
https://github.com/golang/go/blob/go1.27.0/src/net/internal/socktest/switch.go#L57-L66
The result retains the significant bits of the Go int representation. For
Type these are interpreted as signed on a 32-bit Go host. -/
def cookieFamily (cookie : BitVec 64) : BitVec 16 :=
  (cookie >>> 48).setWidth 16

def cookieType (cookie : BitVec 64) : BitVec 32 :=
  ((cookie <<< 16) >>> 32).setWidth 32

def cookieProtocol (cookie : BitVec 64) : BitVec 8 :=
  (cookie &&& 0xff).setWidth 8

theorem cookieFamily_spec (cookie : BitVec 64) :
    cookieFamily cookie = cookie.extractLsb' 48 16 := by
  apply BitVec.eq_of_getLsbD_eq
  intro i hi
  simp [cookieFamily, hi]

theorem cookieType_spec (cookie : BitVec 64) :
    cookieType cookie = cookie.extractLsb' 16 32 := by
  apply BitVec.eq_of_getLsbD_eq
  intro i hi
  have within : 32 + i < 64 := by omega
  have left : ¬ 32 + i < 16 := by omega
  have offset : 32 + i - 16 = 16 + i := by omega
  simp [cookieType, hi, within, left, offset]
  rfl

theorem cookieProtocol_spec (cookie : BitVec 64) :
    cookieProtocol cookie = cookie.extractLsb' 0 8 := by
  apply BitVec.eq_of_getLsbD_eq
  intro i hi
  have mask : (255 : Nat).testBit i = true := by
    change (2^8 - 1 : Nat).testBit i = true
    rw [Nat.testBit_two_pow_sub_one, decide_eq_true hi]
  have within : i < 64 := by omega
  simp [cookieProtocol, hi, BitVec.getLsbD_ofNat, within, mask]

end GoLean.Net.Internal.Socktest
