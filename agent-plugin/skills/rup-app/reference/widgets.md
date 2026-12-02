# रूप widgets

Import with `रूप = "रूप" ल्याउ`, then call `रूप.<name>(…)`. A widget is
only a description (a शब्दकोश); nothing draws until `रूप.चलाउ`.

| Widget | Flutter | What it does |
|---|---|---|
| `पाठ(मान)`, `पाठ(मान, शैली)` | `Text` | text; मान can be any value (numbers show in Nepali digits) |
| `बटन(लेबल, काम)` | `ElevatedButton` | a button; `काम()` runs on tap |
| `इनपुट(संकेत, काम)`, `इनपुट(संकेत, काम, पाठ)` | `TextField` | a one-line text field; `काम(पाठ)` runs after every change. With the third value the field always shows `पाठ` (controlled): keep it in the state, set it to `""` to clear |
| `ठाडो([…])`, `ठाडो([…], शैली)` | `Column` | children top to bottom |
| `तेर्सो([…])`, `तेर्सो([…], शैली)` | `Row` | children left to right |
| `स्क्रोल([…])` | `ListView` | a column that scrolls; use for lists that can grow |
| `केन्द्र(विजेट)` | `Center` | centres its child (takes the full width) |
| `फैलिने(विजेट)` | `Expanded` | inside ठाडो/तेर्सो: takes the space that is left |
| `ठाउँ(नाप)` | `SizedBox` | empty space, नाप dp both ways |
| `किनारा(नाप, विजेट)` | `Padding` | नाप dp of space around the child |
| `बाकस(शैली, विजेट)` | `Container` | a coloured box around the child |
| `चलाउ(शीर्षक, दृश्य)` | `runApp` | opens the app; `दृश्य` is a function with no arguments that returns the root widget |

## शैली (style) keys

| Widget | Key | Value |
|---|---|---|
| पाठ | `आकार` | text size in sp (default १८) |
| पाठ | `रङ` | colour |
| पाठ | `मोटो` | `सही` for bold |
| पाठ | `बीचमा` | `सही` to centre the lines |
| ठाडो | `मिलान` | `"सुरु"` (left, default), `"बीच"` (centre), `"अन्त्य"` (right) |
| तेर्सो | `मिलान` | `"सुरु"` (top), `"बीच"` (middle, default), `"अन्त्य"` (bottom) |
| बाकस | `पृष्ठभूमि` | background colour |
| बाकस | `भित्र` | padding inside, dp |
| बाकस | `गोलाइ` | corner radius, dp |

Colours: `"#1976d2"` (Latin hex), or a Nepali name: कालो, सेतो, रातो,
हरियो, निलो, पहेंलो, सुन्तला, बैजनी, गुलाबी, खैरो, खरानी.

## Layout habits that look right

- Outer padding: wrap the whole screen in `रूप.किनारा(१६, …)`.
- A form row: `रूप.तेर्सो([रूप.फैलिने(रूप.इनपुट(…)), रूप.ठाउँ(८), रूप.बटन(…)])`.
- A list that fills the rest of the screen: `रूप.फैलिने(रूप.स्क्रोल(लहरहरू))`
  as the last child of the main ठाडो.
- A list row: build it in a helper `काम लहर(…)` returning
  `रूप.बाकस({पृष्ठभूमि: "#f1f8e9", भित्र: १२, गोलाइ: ८}, रूप.तेर्सो([…]))`.
- Build widget lists with a loop: `लहरहरू = लहरहरू + [लहर(क, व)]`. The
  helper `लहर` also keeps each row's button handler on its own row (see
  the loop trap in `ratna.md`).
- Nothing yet: show a grey `रूप.पाठ("…", {रङ: "खरानी"})` when
  `लम्बाइ(सूची) == ०`.

## Forms: checking input

Keep the fields' text and a message in the state; check in the button's
handler; show the message only when there is one:

```
अवस्था = {रकम: "", सन्देश: ""}

काम थप्ने()
  होइन अङ्क_मात्र?(अवस्था.रकम) भने          # recipe in ratna.md
    अवस्था.सन्देश = "रकम अङ्कमा लेख्नुहोस्।"
    फर्काउ
  सकियो
  … संख्या(अवस्था.रकम) …                     # safe now
  अवस्था.रकम = ""                             # clears the field
  अवस्था.सन्देश = ""
सकियो

# in दृश्य: build the list of children, add the message only when set
अवस्था.सन्देश != "" भने
  भाग = भाग + [रूप.पाठ(अवस्था.सन्देश, {रङ: "रातो"})]
सकियो
```

## Errors

A failing handler or `दृश्य` shows a red screen with the message and line
(`ratna-rup check` prints it as `✗ रातो स्क्रिन: लाइन N: …`). Wrong
arguments fail at once with a Nepali message, e.g.
`ठाडो को १ औं मान विजेट होइन (संख्या)`: a list item that is not a widget.

## Platform modules

`भण्डार = "भण्डार" ल्याउ` keeps data after the app closes. Android kills
background apps at any time, so save what matters.

| Call | Does |
|---|---|
| `भण्डार.राख(साँचो, मान)` | save text, numbers, सही/गलत, खाली, lists, शब्दकोश |
| `भण्डार.पढ(साँचो, पूर्वनिर्धारित)` | read; returns पूर्वनिर्धारित if nothing was saved |
| `भण्डार.हटाउ(साँचो)` | forget |

Typical: `अवस्था = {सामान: भण्डार.पढ("सामान", [])}` at the start, and
`भण्डार.राख("सामान", अवस्था.सामान)` in every handler that changes it.
`ratna-rup check`/`shot` keep this data in a fresh temporary folder, so each
run starts empty. Add `--store DIR` to two runs to test a reopen: the second
run must show what the first saved.
