import GoLean.Time.ClockArithmetic

namespace GoLean.Time

def timeNow (sec : BitVec 64) (nano : Nat) (mono start : BitVec 64) : LocatedTime :=
  let internal := sec + 62135596800
  let packed := internal - 59453308800
  if mono == 0 || packed.toNat ≥ 2^33 then ⟨⟨BitVec.ofNat 64 nano,internal⟩,2⟩
  else ⟨⟨0x8000000000000000 ||| (packed <<< 30) ||| BitVec.ofNat 64 nano,mono - start⟩,2⟩

def timeSince (target current : LocatedTime) (relativeNano : BitVec 64) (bubbled : Bool) : BitVec 64 :=
  if target.words.wall.getLsbD 63 && !bubbled then subMono relativeNano target.words.ext
  else clockSub current target

def timeUntil (target current : LocatedTime) (relativeNano : BitVec 64) (bubbled : Bool) : BitVec 64 :=
  if target.words.wall.getLsbD 63 && !bubbled then subMono target.words.ext relativeNano
  else clockSub target current

def timerWhen (nano duration : BitVec 64) : BitVec 64 :=
  if duration.toInt ≤ 0 then nano
  else
    let deadline := nano + duration
    if deadline.toInt < 0 then 0x7fffffffffffffff else deadline

def sendTime (current : LocatedTime) (delta : BitVec 64) (canSend : Bool) : Option LocatedTime :=
  if canSend then some (clockAdd current (-delta)) else none

theorem timeNow_wall :
    (timeNow 946684800 17 0 0).words.wall = 17 := rfl

theorem timeSince_same :
    let current := timeNow 946684800 0 0 0
    timeSince current current 0 true = 0 := by decide

theorem timeUntil_same :
    let current := timeNow 946684800 0 0 0
    timeUntil current current 0 true = 0 := by decide

theorem timerWhen_overflow :
    timerWhen 946684800000000000 0x7fffffffffffffff = 0x7fffffffffffffff := by decide

theorem sendTime_drops (current : LocatedTime) (delta : BitVec 64) :
    sendTime current delta false = none := rfl

end GoLean.Time
