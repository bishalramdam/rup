# रत्न, the language of रूप apps

Every line here was checked against the real interpreter.

## Shape of the language

- Keywords are Nepali; **statements end with the verb**: `"नमस्ते" भन`
  (print), `"रूप" ल्याउ` (import), `x फर्काउ` (return).
- Blocks end with `सकियो`. Indentation is for people; `सकियो` is what counts.
- `#` starts a comment.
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

Early return: `मान फर्काउ`. Loops: `रोक` (break), `अर्को` (continue).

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
| `संख्या("१२")` | `१२`: text to a number |
| `साँचाहरू(d)`, `मानहरू(d)` | a शब्दकोश's keys, values |
| `छ?(d, "क")` | whether a key exists |
| `किसिम(x)` | the type's name, e.g. `शब्दकोश` |

To build a new list without changing the old one, use `+`:
`अवस्था.सामान = अवस्था.सामान + [नयाँ]`.

Standard modules: `"गणित" ल्याउ` (math), `"नेपाली" ल्याउ` (number words,
रुपैयाँ format), `"सूची" ल्याउ` (list helpers), `"पाठ" ल्याउ` (text helpers).
