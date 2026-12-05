import GoLean.Internal.Trace.Traceviewer.ViewOptions
import GoLean.Strconv.FloatFormat

namespace GoLean.Internal.Trace.Traceviewer

structure TraceRange where
  start : Int
  stop : Int
  endTime : Int
  deriving Inhabited

structure UtilWindow where
  time : Int
  utilizationBits : UInt64

private def selectRange (ranges : List TraceRange) (time : Int) : TraceRange :=
  (ranges.find? (fun range => range.endTime > time)).getD (ranges.getLast?.getD default)

private def timestampText (time : Int) : List Nat :=
  let milliseconds := Float.ofInt time / 1000000
  match GoLean.Strconv.FloatFormat.formatFloat (BitVec.ofNat 64 milliseconds.toBits.toNat) 103 (-1) 64 with
  | .ok bytes => bytes
  | .error _ => []

/-- Go 1.27.0, src/internal/trace/traceviewer/mmu.go:405–414. -/
def newLinkedUtilWindow (ranges : List TraceRange) (w : UtilWindow) (duration : Int) :
    UtilWindow × List Nat :=
  let range := selectRange ranges w.time
  let stop := (BitVec.ofInt 64 (w.time + duration)).toInt
  (w, rangeUrl [112, 114, 111, 99] range.start range.stop ++
      [35] ++ timestampText w.time ++ [58] ++ timestampText stop)

theorem newLinkedUtilWindow_retains (ranges : List TraceRange) (w : UtilWindow) (duration : Int) :
    (newLinkedUtilWindow ranges w duration).1 = w := rfl

theorem newLinkedUtilWindow_noRanges (w : UtilWindow) (duration : Int) :
    (newLinkedUtilWindow [] w duration).2 =
      rangeUrl [112, 114, 111, 99] 0 0 ++ [35] ++ timestampText w.time ++ [58] ++
        timestampText (BitVec.ofInt 64 (w.time + duration)).toInt := rfl

end GoLean.Internal.Trace.Traceviewer
