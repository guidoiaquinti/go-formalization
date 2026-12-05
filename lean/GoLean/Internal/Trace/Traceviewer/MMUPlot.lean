namespace GoLean.Internal.Trace.Traceviewer

structure MMUPlotInputs where
  endpoints : List (Int × Int)
  mmu : Int → Float
  mud : Int → List Float → List Float

structure MMUPlot where
  xMin : Nat
  xMax : Int
  quantiles : Option (List Float)
  curve : List (Int × List Float)

/-- Go 1.27.0, src/internal/trace/traceviewer/mmu.go:114–174.
Successful inputs supply nonempty series endpoints, a positive trace span,
and the two curve evaluators. -/
def mmuHandlePlot (input : Option MMUPlotInputs) (flags : String) : Option MMUPlot :=
  input.map fun data =>
    let quantiles : Option (List Float) :=
      if (flags.splitOn "|").contains "mut" then some [0, 0.001, 0.01, 0.05]
      else none
    let xMin : Nat := ([1000000000, 1000000, 1000].find?
      (fun size => data.mmu (Int.ofNat size) < 0.0001)).getD 1
    let first := data.endpoints.headD (0, 0)
    let (start, stop) := data.endpoints.foldl
      (fun (lo, hi) (a, b) => (min lo a, max hi b)) first
    let maxSpan := (BitVec.ofInt 64 (stop - start)).toInt
    let xMax := min (Int.ofNat (xMin * 1000000)) maxSpan
    let lo := (Float.ofNat xMin).log
    let hi := (Float.ofInt xMax).log
    let rows := (List.range 100).map fun idx =>
      let window := Int.ofNat (((Float.ofNat idx / 99 * (hi - lo) + lo).exp).toUInt64.toNat)
      let samples := match quantiles with
        | none => [data.mmu window]
        | some q => ((data.mud window q).take q.length ++ List.replicate q.length 0).take q.length
      (window, samples)
    ⟨xMin, xMax, quantiles, rows⟩

theorem mmuHandlePlot_lookupError (flags : String) :
    mmuHandlePlot none flags = none := rfl

theorem mmuHandlePlot_sampleCount (data : MMUPlotInputs) (flags : String) :
    ((mmuHandlePlot (some data) flags).map (fun plot => plot.curve.length)) = some 100 := by
  simp [mmuHandlePlot]

end GoLean.Internal.Trace.Traceviewer
