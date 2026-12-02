# बोली UI redesign: "Rhododendron" (लालीगुराँस)

Approved by the user on 2026-12-02.

## Intent

बोली works (text to speech, voice cloning, saved key), but every control is
the same full-width blue button, the main action is small, and status sits
far from the action. Make it modern and minimalist, so it feels like a real
app. Functionality stays exactly as it is.

## Goals, non-goals, anti-goals

- Goals: a clear hierarchy (one main action per screen), a calm palette with
  one accent, icons, a live voice ring while recording, and concise copy.
- Non-goals: dark mode, new features, animations beyond the voice ring.
- Anti-goals: the generic AI look (identical cards with grey shadows,
  middle-dot meta strings, all-blue buttons), and losing any behaviour.

## Approach (the user's pick: "my call")

Improve रूप's widgets (theme, button styles, icons, choice rows, outlined
boxes, the voice ring) and then rewrite बोली's views with them. Rejected:
styling बोली only with the existing widgets (no icons, one button style, so
the hierarchy can't be expressed), and a native Android-widget renderer
(path D, far too big for a polish).

## Tokens

| Token | Value | Use |
|---|---|---|
| Crimson | `#C8102E` | the only accent: main button, selection, progress, errors |
| Snow | `#F7F8FA` | background |
| Surface | `#FFFFFF`, border `#E3E7ED` | text box, cards; no shadows |
| Ink | `#16202B` | text |
| Slate | `#6B7785` | hints, counts, secondary text |

Type: Noto Sans Devanagari only. 28 bold title, 20 for the text being typed,
16 body, 13 captions. Left aligned, except the centred speak/record block.
Spacing on a 4 dp grid; screen padding 20.

## Screens

Main: a title row (title left, a quiet key icon right) → a one-line
subtitle → a large outlined text box with a count inside → samples as quiet
text buttons → voices as radio rows (a crimson dot for the selected one; a
delete icon on clones) → "+ नयाँ आवाज बनाउनुहोस्" as a quiet button → the
80 dp crimson round speak button, centred, with its label → a one-line status
→ replay/stop as quiet icon buttons, only after audio exists.

Clone: a back icon and a title → the sentence to read, with a crimson left
rule → the round mic button with a ring that grows with loudness, plus a
timer → a thin crimson progress bar toward 10 s → the name fields → the
consent check box → one full-width filled "आवाज बनाउनुहोस्".

Key: the title, one explanatory line, the hidden field, a filled save button.

## रूप additions (all opt-in; existing apps unchanged)

- `चलाउ(शीर्षक, दृश्य, शैली)`: theme with `रङ` (accent) and `पृष्ठभूमि`.
- `बटन` शैली: `किसिम` = "मुख्य" (filled, default) | "हल्का" (text only) |
  "गोलो" (round), `प्रतीक` (an icon name), `पूरा` (full width), `नाप`.
- `प्रतीक(नाम)`: an icon on its own.
- `छनोट` शैली `{किसिम: "एक"}`: a radio look for pick-one lists.
- `बाकस` शैली: `रेखा` (border colour), `बायाँ_रेखा` (a left rule).
- Round button शैली `घेरा`: ०…१, draws a ring that grows with the value.

## Left to the builder

Exact icon choices, small spacing values, and copy polish within the
direction above.
