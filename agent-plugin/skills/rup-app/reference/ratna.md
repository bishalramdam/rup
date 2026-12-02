# रत्न, the language of रूप apps

Every line here was checked against the real interpreter.

## Shape of the language

- Keywords are Nepali; **statements end with the verb**: `"नमस्ते" भन`
  (print), `"रूप" ल्याउ` (import), `x फर्काउ` (return).
- Blocks end with `सकियो`. Indentation is for people; `सकियो` is what counts.
- `#` starts a comment.
- **Keywords** (never use them as names, keys or function names):
  काम सकियो भने नत्र हुन्जेल हरेक मा फर्काउ **रोक** अर्को सही गलत **खाली** र
  वा होइन. So stopping sound is `आवाज.बन्द()`, not `रोक`.
- `भने … नत्र … सकियो` is a statement, not a value: build a list or
  variable first, then use it.
- Numbers: Nepali `१२` or Latin `12`, the same value. Output always uses
  Nepali digits.

## Values

| Write | What it is |
|---|---|
| `१२`, `३.५` | पूर्णांक (whole), दशमलव (decimal) |
| `"नमस्ते, #{नाम}!"` | पाठ (text); `#{…}` inserts a value |
| `सही`, `गलत` | true, false |
| `खाली` | nothing (nil). **A keyword**: no variable or key may be named `खाली` |
| `[१, २, ३]` | सूची (list); `l[०]` is the first item |
| `{नाम: "राम", उमेर: २०}` | शब्दकोश (dictionary); keys are text |

Dictionary access: `d.नाम` or `d["नाम"]`. A missing key with a default:
`d["ग"] वा "छैन"`. Set: `d.नाम = "सीता"`, `d["नयाँ"] = १`, `d.उमेर += १`.

## Operators

`+ - * /`, `== != < > <= >=`, `र` (and), `वा` (or), `होइन` (not).

`होइन` goes **in front**, unlike verbs: `होइन छ?(d, "क") भने … सकियो`.

- `७ / २` is `३`: whole numbers divide to a whole number. Use `७.० / २`
  for `३.५`.
- `+` joins text (`"ab" + "c"`) and lists (`[१] + [२]`).

## Control flow

```
x > १०० भने
  "ठूलो" भन
नत्र
  "सानो" भन
सकियो

x != ३ भने "होइन ३" भन सकियो     # one-line if

i = ०
i < ५ हुन्जेल                     # while
  i += १
सकियो

सूची मा हरेक वस्तु                # for each
  वस्तु भन
सकियो
```

## Functions

```
काम दुई_गुणा(n)          # a named function: its own isolated scope
  n * २                  # the last value is returned
सकियो

बढाउ = काम(n) n + १ सकियो   # a function value (closure), may be inline
```

**Scope trap.** Inside `काम नाम()`, `x = …` makes a new local even when a
top-level `x` exists, and a closure created inside it can't change a
top-level variable either. So keep app state in a शब्दकोश and change its
keys: `अवस्था.x = …` always works.

**Name trap.** `म.काम(…)` first looks for a function or value named
`काम` in your program, Ruby style, before the module's own. So a global
with the same name as a module function breaks the call: with
`ट्याबहरू = [...]` at the top, `रूप.ट्याबहरू(...)` fails with "सूची लाई काम
जसरी बोलाउन मिल्दैन". Never name your variables like the widgets or module
functions you call (`पाठ`, `बटन`, `ट्याबहरू`, `बजाउ` …); add a suffix
(`ट्याब_सूची`).

Early return: `मान फर्काउ`, or a bare `फर्काउ` to stop with nothing.
Loops: `रोक` (break), `अर्को` (continue). Names may end in `?` for yes/no
functions (`अङ्क_मात्र?`), like the builtin `छ?`. Lists and शब्दकोश
literals may run over several lines.

**Loop trap.** A closure made inside a loop sees the loop variable's
*last* value, like Python's late binding:

```
[१, २, ३] मा हरेक i
  थप(l, काम() i सकियो)      # every function returns ३
सकियो
```

Make the closure in a helper function instead; each call keeps its own
value:

```
काम देखाउने_काम(i)
  काम() i सकियो             # this closure keeps its own i
सकियो

[१, २, ३] मा हरेक i
  थप(l, देखाउने_काम(i))      # the functions return १, २, ३
सकियो
```

In a रूप app this is the row helper: `काम लहर(क, व)` builds a row whose
button calls `काम() हटाउने(क) सकियो`, and the loop calls `लहर(क, व)`.

## Useful builtins

| Call | Result |
|---|---|
| `लम्बाइ(l)` | length of a list or शब्दकोश; for text, the number of Nepali syllables (अक्षर): `लम्बाइ("नमस्ते")` is `३` |
| `थप(l, x)` | appends x **to l itself** (changes l) |
| `हटाउ(l)` | removes and returns l's last item (changes l) |
| `पहिलो(l)`, `अन्तिम(l)` | first, last item |
| `बदल(l, काम(x) … सकियो)` | a new list, each item changed (map) |
| `छान(l, काम(x) … सकियो)` | a new list of the items that pass (filter) |
| `मिलाउ(l)` | a sorted copy |
| `जम्मा(l)` | the sum |
| `जोड(l, ", ")` | the items joined into text |
| `शब्द(४२)` | `"४२"`: a value as text |
| `संख्या("१२")` | `१२`: text of a whole number to a number. **Stops the program** on anything else (`"12.5"`, `"abc"`, `""`): check first, see below |
| `दशमलव("12.5")` | `१२.५`: text to a decimal; also stops the program on bad text |
| `साँचाहरू(d)`, `मानहरू(d)` | a शब्दकोश's keys, values |
| `छ?(d, "क")` | whether a शब्दकोश has a key, or a text contains a piece: `छ?("abc", "b")` |
| `किसिम(x)` | the type's name, e.g. `शब्दकोश` |

`पाठ मा हरेक अ` loops over a text's letters, one Nepali syllable at a
time (`"नमस्ते"` gives न, म, स्ते). An empty list: `लम्बाइ(l) == ०`.

## Recipes

```
# a new list with one more item (the old list stays as it was)
अवस्था.सामान = अवस्था.सामान + [नयाँ]

# a new list without the item at position स्थान (counting from ०)
काम बिना(l, स्थान)
  नयाँ = []
  क = ०
  l मा हरेक व
    क != स्थान भने थप(नयाँ, व) सकियो
    क += १
  सकियो
  नयाँ
सकियो

# is this text a whole number? Check before संख्या(…)
अङ्कहरू = "०१२३४५६७८९0123456789"
काम अङ्क_मात्र?(पाठ)
  पाठ == "" भने गलत फर्काउ सकियो
  पाठ मा हरेक अ
    होइन छ?(अङ्कहरू, अ) भने गलत फर्काउ सकियो
  सकियो
  सही
सकियो
```

Standard modules: `"गणित" ल्याउ` (math), `"नेपाली" ल्याउ` (number words,
रुपैयाँ format), `"सूची" ल्याउ` (list helpers), `"पाठ" ल्याउ` (text helpers).
