namespace GoLean.Runtime.PackedPageSummary

private def maxValue : UInt64 := 1 <<< (21 : UInt64)
private def mask : UInt64 := maxValue - 1
private def full : UInt64 := 1 <<< (63 : UInt64)

def packPallocSum (start max endCount : UInt64) : UInt64 :=
  if max == maxValue then full
  else (start &&& mask) ||| ((max &&& mask) <<< (21 : UInt64)) |||
    ((endCount &&& mask) <<< (42 : UInt64))

def start (p : UInt64) : UInt64 :=
  if p &&& full != 0 then maxValue else p &&& mask

def max (p : UInt64) : UInt64 :=
  if p &&& full != 0 then maxValue else (p >>> (21 : UInt64)) &&& mask

def finish (p : UInt64) : UInt64 :=
  if p &&& full != 0 then maxValue else (p >>> (42 : UInt64)) &&& mask

def unpack (p : UInt64) : UInt64 × UInt64 × UInt64 := (start p, max p, finish p)

theorem packPallocSum_full (a c : UInt64) :
    packPallocSum a 2097152 c = 9223372036854775808 := rfl
theorem start_low : start 2097155 = 3 := rfl
theorem max_middle : max 2097155 = 1 := rfl
theorem finish_high : finish 13194139533312 = 3 := rfl
theorem unpack_sentinel : unpack 9223372036854775809 = (2097152, 2097152, 2097152) := rfl

end GoLean.Runtime.PackedPageSummary
