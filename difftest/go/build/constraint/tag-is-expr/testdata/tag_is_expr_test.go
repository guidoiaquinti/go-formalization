package constraint

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanExprMarkers(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TAG_IS_EXPR_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewScanner(file)
	for row := 0; input.Scan(); row++ {
		fields := strings.Fields(input.Text())
		var receiver *TagExpr
		switch {
		case len(fields) == 1 && fields[0] == "0":
		case len(fields) > 0 && fields[0] == "1":
			var bytes []byte
			for _, field := range fields[1:] {
				value, err := strconv.ParseUint(field, 10, 8)
				if err != nil {
					t.Fatalf("row %d: %v", row, err)
				}
				bytes = append(bytes, byte(value))
			}
			receiver = &TagExpr{Tag: string(bytes)}
		default:
			t.Fatalf("row %d: invalid receiver", row)
		}

		var want string
		if receiver != nil {
			want = receiver.Tag
		}
		if receiver != nil {
			first, ok := tag(want).(*TagExpr)
			if !ok || first == nil || first.Tag != want {
				t.Fatalf("row %d: tag(%q) did not return a non-nil TagExpr containing the input", row, want)
			}
			second, ok := tag(want).(*TagExpr)
			if !ok || second == nil || second == first || second.Tag != want {
				t.Fatalf("row %d: repeated tag(%q) did not return a distinct matching TagExpr", row, want)
			}
		}
		var child Expr
		if receiver != nil {
			child = receiver
		}
		first, ok := not(child).(*NotExpr)
		if !ok || first == nil || first.X != child {
			t.Fatalf("row %d: not did not preserve the child in a non-nil NotExpr", row)
		}
		second, ok := not(child).(*NotExpr)
		if !ok || second == nil || second == first || second.X != child {
			t.Fatalf("row %d: repeated not call did not return a distinct matching NotExpr", row)
		}

		var negation *NotExpr
		var conjunction *AndExpr
		var disjunction *OrExpr
		other := &TagExpr{}
		firstAnd, ok := and(child, other).(*AndExpr)
		if !ok || firstAnd == nil || firstAnd.X != child || firstAnd.Y != other {
			t.Fatalf("row %d: and did not preserve both children in a non-nil AndExpr", row)
		}
		secondAnd, ok := and(child, other).(*AndExpr)
		if !ok || secondAnd == nil || secondAnd == firstAnd || secondAnd.X != child || secondAnd.Y != other {
			t.Fatalf("row %d: repeated and call did not return a distinct matching AndExpr", row)
		}
		firstOr, ok := or(other, child).(*OrExpr)
		if !ok || firstOr == nil || firstOr.X != other || firstOr.Y != child {
			t.Fatalf("row %d: or did not preserve both children in a non-nil OrExpr", row)
		}
		secondOr, ok := or(other, child).(*OrExpr)
		if !ok || secondOr == nil || secondOr == firstOr || secondOr.X != other || secondOr.Y != child {
			t.Fatalf("row %d: repeated or call did not return a distinct matching OrExpr", row)
		}
		if receiver != nil {
			negation = &NotExpr{X: receiver}
			conjunction = &AndExpr{X: receiver, Y: other}
			disjunction = &OrExpr{X: receiver, Y: other}
		}
		receiver.isExpr()
		negation.isExpr()
		conjunction.isExpr()
		if conjunction != nil && (conjunction.X != receiver || conjunction.Y != other || other.Tag != "") {
			t.Fatalf("row %d: AndExpr children changed", row)
		}
		disjunction.isExpr()
		if disjunction != nil && (disjunction.X != receiver || disjunction.Y != other || other.Tag != "") {
			t.Fatalf("row %d: OrExpr children changed", row)
		}
		if negation != nil && negation.X != receiver {
			t.Fatalf("row %d: NotExpr child changed", row)
		}
		if receiver != nil && receiver.Tag != want {
			t.Fatalf("row %d: Tag changed from %q to %q", row, want, receiver.Tag)
		}
	}
	if err := input.Err(); err != nil {
		t.Fatal(err)
	}
}
