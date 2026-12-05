import GoLean.Text.Scanner.PositionIsValid

namespace GoLean.Text.Scanner

/-- Format the filename and, when valid, the signed decimal coordinates.
Go 1.27.0, text/scanner/scanner.go:36–48. Go strings are byte sequences. -/
def positionFilename (filename : List UInt8) : List UInt8 :=
  if filename.isEmpty then "<input>".toUTF8.data.toList else filename

def positionString (filename : List UInt8) (line column : Int) : List UInt8 :=
  let name := positionFilename filename
  if positionIsValid (some line) == some true then
    name ++ (":" ++ toString line ++ ":" ++ toString column).toUTF8.data.toList
  else
    name

theorem positionString_invalid (filename : List UInt8) (line column : Int)
    (invalid : line ≤ 0) :
    positionString filename line column = positionFilename filename := by
  simp [positionString, positionIsValid, show ¬ 0 < line by omega]

theorem positionString_valid (filename : List UInt8) (line column : Int)
    (valid : 0 < line) :
    positionString filename line column =
      positionFilename filename ++ (":" ++ toString line ++ ":" ++ toString column).toUTF8.data.toList := by
  simp [positionString, positionIsValid, valid]

end GoLean.Text.Scanner
