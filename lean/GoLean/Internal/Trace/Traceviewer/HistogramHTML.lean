import GoLean.Time.DurationText

namespace GoLean.Internal.Trace.Traceviewer

structure HistogramDisplay where
  count : Nat
  buckets : List Nat
  minimum : Nat
  maximum : Nat

/-- Go 1.27.0, src/internal/trace/traceviewer/histogram.go:51–85.
Bucket minima are supplied by the separately modeled BucketMin operation. -/
def histogramToHTML (histogram : Option HistogramDisplay) (boundary : Nat → Int)
    (url : Int → Int → String) : String :=
  match histogram with
  | none => ""
  | some h =>
    if h.count = 0 then ""
    else
      let maxCount := h.buckets.foldl max 0
      let row := fun offset =>
        let index := h.minimum + offset
        let count := h.buckets[index]?.getD 0
        let tick := GoLean.Time.durationString (boundary index)
        let label := if count > 0 then
          "<a href=" ++ url (boundary index) (boundary (index + 1)) ++ ">" ++ tick ++ "</a>"
          else tick
        "<tr><td class=\"histoTime\" align=\"right\">" ++ label ++ "</td>" ++
          s!"<td><div style=\"width:{count * 400 / maxCount}px;background:blue;position:relative\">&nbsp;</div></td>" ++
          s!"<td align=\"right\"><div style=\"position:relative\">{count}</div></td></tr>\n"
      let rows := String.join ((List.range (h.maximum + 1 - h.minimum)).map row)
      "<table>" ++ rows ++ "<tr><td align=\"right\">" ++
        GoLean.Time.durationString (boundary (h.maximum + 1)) ++ "</td></tr></table>"

theorem histogramToHTML_nil (boundary : Nat → Int) (url : Int → Int → String) :
    histogramToHTML none boundary url = "" := rfl

theorem histogramToHTML_zero (h : HistogramDisplay) (boundary : Nat → Int)
    (url : Int → Int → String) (empty : h.count = 0) :
    histogramToHTML (some h) boundary url = "" := by
  simp [histogramToHTML, empty]

end GoLean.Internal.Trace.Traceviewer
