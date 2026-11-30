# Text loss when stripping textarea markup

Go's internal `stripTags` says it returns the text content of an HTML snippet.
In a textarea, the HTML tokenizer treats a less-than sign followed by a space
as a text character. Escaping that text into a quoted attribute should encode
the character as `&lt;` and retain surrounding text. The public
`html/template` test exercises the quoted attribute path using a
`template.HTML` value. [Pinned stripTags implementation](https://github.com/golang/go/blob/go1.27.0/src/html/template/html.go#L181) · [HTML RCDATA tokenizer](https://html.spec.whatwg.org/multipage/parsing.html#rcdata-less-than-sign-state)

On Go 1.27.0 darwin/arm64 the public entry point produced these results.

| Input | Expected title source | Observed title source |
| --- | --- | --- |
| `<textarea>a &lt; b</textarea>` | `a &lt; b` | `a &lt; b` |
| `<textarea>a < b</textarea>` | `a &lt; b` | `a ` |
| `<textarea>a < b < c</textarea>` | `a &lt; b &lt; c` | `a &lt; b ` |

The RCDATA transition ends just before the real closing tag. On a state
change, the backward scan in `stripTags` looks for a less-than sign within
the already-consumed text and treats the last match as the tag start.
That drops the final literal less-than sign and the text after it.

The contract check exits unsuccessfully on the two pinned disagreements.
Its replay checks all three pinned outputs. The data loss reproduces
through a public API. Whether this normalization is an intended public
behavior remains open.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/html/template/literal-markup/contract
GOTOOLCHAIN=go1.27.0 go run ./difftest/html/template/literal-markup/contract -replay
```

[Go contract check](../../../../difftest/html/template/literal-markup/contract/main.go) · [Lean model](../../../../lean/GoLean/Html/Template/LiteralMarkup.lean)
