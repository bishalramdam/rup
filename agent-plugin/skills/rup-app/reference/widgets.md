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
| `स्क्रोल([…], {अन्त्यमा: सही})` | `ListView` (reverse) | starts at the end and follows new items (chat) |
| `स्क्रोल([…])` | `ListView` | a column that scrolls; use for lists that can grow |
| `केन्द्र(विजेट)` | `Center` | centres its child (takes the full width) |
| `फैलिने(विजेट)` | `Expanded` | inside ठाडो/तेर्सो: takes the space that is left |
| `ठाउँ(नाप)` | `SizedBox` | empty space, नाप dp both ways |
| `किनारा(नाप, विजेट)` | `Padding` | नाप dp of space around the child |
| `बाकस(शैली, विजेट)` | `Container` | a coloured box around the child |
| `छनोट(लेबल, मान, काम)` | `CheckboxListTile` | a check box showing मान (सही/गलत); `काम(नयाँ_मान)` runs on tap. Keep the value in the state. `--tap "लेबल"` toggles it |
| `चलाउ(शीर्षक, दृश्य)` | `runApp` | opens the app; `दृश्य` is a function with no arguments that returns the root widget |

## Looking modern: theme, button kinds, icons

Give the app one accent colour and a calm background in `चलाउ`, and let
one element per screen be bold:

```
रूप.चलाउ("नाम", दृश्य, {रङ: "#C8102E", पृष्ठभूमि: "#F7F8FA", पाठ: "#16202B"})
```

| Option | Gives |
|---|---|
| `बटन(ल, का, {किसिम: "मुख्य"})` | filled with the accent (the default once a शैली is given); add `पूरा: सही` for full width |
| `बटन(ल, का, {किसिम: "हल्का"})` | text only, in the accent colour, as wide as its text: links, secondary actions |
| `बटन(ल, का, {किसिम: "हल्का", प्रतीक: "कुञ्जी", केवल_प्रतीक: सही})` | an icon-only quiet button (लेबल stays its description for `--tap`) |
| `बटन(ल, का, {किसिम: "गोलो", प्रतीक: "चलाउ", नाप: ८४})` | a round accent button with a white icon: the screen's main action |
| `… किसिम: "गोलो", घुम्दै: सही` | a spinner instead of the icon, while waiting |
| `… किसिम: "गोलो", घेरा: माइक.स्तर()` | soft rings that grow with the value (a live voice meter) |
| `प्रतीक(नाम, {रङ, नाप})` | an icon on its own |
| `थुप्रो(आधार, माथि, {मिलान: "तल_बायाँ", बाहिर_थिच: काम})` | `Stack`: माथि floats over आधार (a menu, a popup); `खाली` = nothing floats; a tap outside calls `बाहिर_थिच` |
| `बटन(ल, का, {किसिम: "सूची", प्रतीक: "क्यामेरा"})` | a menu row: icon in a light circle, then the label (put rows in a `बाकस({चौडाइ: २६०, …})`) |
| `इनपुट(…, {रेखा_बिना: सही})` | a field without its own frame, to sit inside a pill-shaped `बाकस({गोलाइ: २८, रेखा: …})` (a chat bar) |
| `स्लाइडर(मान, न्यून, अधिक, काम(नयाँ), {पाइला: ०.१})` | a slider (Flutter's `Slider`), controlled; `पाइला` rounds, whole steps give whole numbers |
| `ट्याबहरू([{नाम, प्रतीक}, …], छानिएको, काम(क्रम))` | a bottom tab bar; put it last in a `ठाडो` whose content above is `फैलिने`. `--tap "नाम"` opens a tab |
| `छनोट(ल, मान, का, {किसिम: "एक"})` | a radio row for pick-one lists; a tap always calls `का(सही)` |
| `बाकस({… रेखा: "#E3E7ED", बायाँ_रेखा: "#C8102E"}, …)` | a 1 dp border and/or a 3 dp left rule (quotes, callouts) |
| `पाठ(…, {दायाँ: सही})` | right-aligned (counters) |
| `इनपुट(…, …, …, {आकार: २०})` | a styled field: white, rounded, accent border while focused |

Icon names: चलाउ (play), बन्द (stop), फेरि (replay), माइक, कुञ्जी (key),
मेटाउ (delete), पछाडि (back), थप (add), ठीक (done), आवाज (sound),
किताब (book), बोली (speaking person), फेरि_बनाउ (make again).

## Apps with several files (tabs)

A bigger app is a folder: `मुख्य.ra` starts it and imports the others with
`"./बोल.ra" ल्याउ`. Shared state lives in one module (`साझा.ra`) that
every tab imports; modules load once, so `साझा.अवस्था` is the same object
everywhere. Each tab module exports `दृश्य`. Check it with
`ratna-rup check app/मुख्य.ra`; build it with
`./build-android.sh app np.ratna.x` (the folder, not a file). An
unknown name is an error listing these.

Centre text under a centred round button with `बीचमा: सही`. Put the
status line next to the action that caused it, not at the top of the
screen. The बोली app (https://github.com/bishalramdam/boli, a tabbed folder
app) is a complete modern example.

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

## Text field options

A fourth value to `इनपुट` is a शैली: `{गोप्य: सही}` shows dots instead of
the text (passwords, API keys; `ratna-rup` logs show `••••` too), and
`{धेरै_लाइन: सही}` allows several lines.

## Platform modules

### जाल (network)

`जाल.पठाउ(अनुरोध, काम(जवाफ) … सकियो)` sends an HTTP request **without
freezing the screen**: it returns at once, and `काम(जवाफ)` runs later, like
a tap handler, after which the screen rebuilds. Call it from a handler
(after `रूप.चलाउ`). Show a "working…" state meanwhile.

| अनुरोध key | Meaning |
|---|---|
| `ठेगाना` | URL, `https://…` (required) |
| `विधि` | `"GET"`, `"POST"` …; default GET, or POST when there is a शरीर |
| `टाउको` | headers: `{"Authorization": "Bearer " + कुञ्जी}` |
| `शरीर` | a शब्दकोश/सूची (sent as JSON) or text. English keys work: `{model: "x", input: पाठ}` |
| `फाइल` | save a successful body to this file name in the app's folder (audio, images) |
| `क्यास` | `सही` (with `फाइल`): the same method + address + body is answered from a saved copy, without the network; `जवाफ.क्यासबाट` says which. Use it for anything costly that gives the same answer for the same input (speech, images) |
| `फाराम` | a multipart form instead of शरीर: `{name: "x", sample: {फाइल: path}}`; a value `{फाइल: path}` uploads that file |

| जवाफ key | Meaning |
|---|---|
| `स्थिति` | HTTP status; `०` when there was no connection |
| `शरीर` | the body as text (when not saved to a file) |
| `डेटा` | the body parsed, when it is JSON: `ज.डेटा.error.message` |
| `फाइल` | the saved file's path |
| `त्रुटि` | why it failed (no connection, or a non-2xx status) |

Handle at least: success, `४०१`/`४०३` (bad key), `०` (offline), and any
other status.

**Streaming** (chat answers word by word): `जाल.धारा(अनुरोध, काम(टुक्रा),
काम(जवाफ))` with `stream: सही` in the शरीर. Each Server-Sent Event's data
arrives parsed as a `टुक्रा`, in order (for OpenAI-style chat:
`ट.choices[०].delta.content`, which can be `खाली`: check with `छ?` and
`वा ""`); `जवाफ` comes last with `स्थिति` (and `त्रुटि` if refused). Append
pieces to the last message; the screen rebuilds after each. `ratna-rup check` waits for answers and logs each request as
`→ जाल: POST host/path → २००` (headers are never logged).

### आवाज (sound)

`आवाज.बजाउ(फाइल)` plays an audio file (MP3, WAV, OGG), usually
`जवाफ.फाइल`; `आवाज.बन्द()` stops. `आवाज.बज्दैछ?()` is सही while sound
plays and `आवाज.प्रगति()` how far (०…१); the screen rebuilds as it plays
and when it ends. So never show "playing…" from your own state: read
`बज्दैछ?` in `दृश्य`, and one round button can be ▶ / ⟳ (`घुम्दै: सही`
while a request runs) / ■ by itself. Headless runs log `→ आवाज: बज्यो: …`
instead of playing.

### माइक (microphone)

`ज = माइक.सुरु("namuna.ogg")` starts recording (Ogg/Opus) into the app's
folder; `ज.सुरु` is सही, or गलत with `ज.कारण` in Nepali. On Android the
first call opens the system permission dialog and returns गलत: show
`ज.कारण` and let the user tap again. `फाइल = माइक.बन्द()` stops and returns
the file's path, or `खाली` if nothing was recorded. Headless: pass
`--mic SAMPLE.ogg` and the "microphone" records that file.

### तस्बिर (photo)

`तस्बिर.छान(काम(ज) … सकियो)` opens the phone's photo picker (a file
dialog on computers) and returns at once; `ज` is `{फाइल: path}`,
`{रद्द: सही}` (cancelled) or `{त्रुटि: "…"}`. The photo arrives upright
(EXIF rotation applied) as a JPEG of at most 1600 px. `तस्बिर.डेटा(फाइल)`
makes a `data:image/jpeg;base64,…` text for JSON APIs (OCR, vision).
Headless: `--image FILE` is "picked".

### Camera and files

`तस्बिर.खिच(काम(ज))` takes a photo with the phone's camera app (no camera
permission needed; nothing stays in the gallery) and answers like
`तस्बिर.छान`. Computers answer `{त्रुटि}`. `फाइल = "फाइल" ल्याउ`, then
`फाइल.छान(काम(ज))` picks any file: `ज.किसिम` is `"तस्बिर"` (prepared like a
photo), `"पाठ"` (UTF-8 text, also in `ज.पाठ`) or `"अन्य"` (with `त्रुटि`).
Headless: `--image FILE` stands in for both.

### समय (time)

`समय.आज()` is today's date as `"2026-12-02"` (for forms and APIs).

### Consent

Anything that records or clones a person's voice must ask for that
person's consent in the app: who they are (a name field) and an explicit
`छनोट` they tick. Send both to the API when it records consent.

### Secrets (API keys)

Never write a key into the `.ra` file: an APK can be unzipped by anyone.
Ask for it in the app with a `{गोप्य: सही}` field, keep it with
`भण्डार.राख("कुञ्जी", …)` (the app's private folder), and offer a way to
change it. `साझा.ra` in the बोली app (https://github.com/bishalramdam/boli)
shows the whole pattern.

### भण्डार (saved data)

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
