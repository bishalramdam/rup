# Patched third-party code

## gioui.org (Gio v0.10.3)

`gioui.org/` is an unmodified copy of Gio v0.10.3 (MIT / Unlicense, see
its `LICENSE`) except for the change below. `go.mod` uses it through
`replace gioui.org => ./third_party/gioui.org`.

### Vowel signs drawn on the wrong side (text/gotext.go, Shape)

The shaper (go-text, a HarfBuzz port) gives a mark's horizontal offset.
For Devanagari it is negative on wide letters: the े on क must move 221
font units left (`hb-shape` agrees: `eMatra-deva=0@-221,0`). Gio's
vector-outline path subtracted the offset, so the sign moved right instead
and sat after the letter: के, कु, कं … looked broken. Gio's bitmap-glyph
path already adds it; the fix makes the outline path agree:

```diff
-			X: fixedToFloat((g.X - x) - g.Offset.X),
+			X: fixedToFloat((g.X - x) + g.Offset.X),
```

Still present upstream in v0.10.3 and on main (2026-11-30). Guarded by
`TestDevanagariMarkPosition`, which fails without the patch.

**When upgrading Gio:** copy the new version here, re-apply the patch (or
drop it if upstream fixed it), and run `go test ./...`.
