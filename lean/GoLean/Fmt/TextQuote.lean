import GoLean.Fmt.TextPadding
import GoLean.Strconv.CanBackquote
import GoLean.Strconv.QuoteString

namespace GoLean.Fmt

private def canQuoteText (data : List Nat) : Bool :=
  GoLean.Strconv.canBackquote ⟨(data.map UInt8.ofNat).toArray⟩

/-- Go 1.27.0 fmt/format.go:447–459. Precision truncates the input before
the decision to use a raw string. Width applies to the complete literal. -/
def fmtQ (opts : TextOptions) (sharp plus : Bool) (data : List Nat) : List Nat :=
  let truncated := truncateString opts data
  if sharp && canQuoteText truncated then
    padString opts ([96] ++ truncated ++ [96])
  else
    pad opts (if plus then GoLean.Strconv.QuoteString.appendQuoteToASCII [] truncated
      else GoLean.Strconv.QuoteString.appendQuote [] truncated)

theorem fmtQ_raw_priority (opts : TextOptions) (plus : Bool) (data : List Nat)
    (eligible : GoLean.Strconv.canBackquote
      ⟨((truncateString opts data).map UInt8.ofNat).toArray⟩ = true) :
    fmtQ opts true plus data =
      padString opts ([96] ++ truncateString opts data ++ [96]) := by
  simp [fmtQ, canQuoteText, eligible]

end GoLean.Fmt
