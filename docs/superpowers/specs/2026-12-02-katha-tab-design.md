# कथा tab and tabbed बोली: design

Approved by the user on 2026-12-02 (with one addition: their own prompt).

## Intent

बोली grows from one screen into an app of tabs. The first new tab, **कथा**,
writes short Nepali stories for children with HimalayaAI's LLM and reads
them aloud with the TTS voices from the बोल tab (including cloned voices).
The models are free during launch; the cache keeps replays free later.

## Goals / non-goals

- Goals: a bottom tab bar (बोल, कथा); a story from a topic **or the user's
  own prompt**, an age band and an optional hero name; read aloud with the
  chosen voice; saved stories to reopen; each tab its own `.ra` file.
- Non-goals: illustrations, sharing, stories longer than one TTS call
  (about 1,500 characters), streaming text.
- Anti-goals: sending personal data to the free model (Tarka keeps free
  requests for evaluation); losing any बोल behaviour.

## Decisions

- Model: `himalaya-gemma-4-bf16` (free, 4K context). Measured: 7.5 s,
  coherent child-friendly Nepali. q8 was 35 s; the 0.5B model incoherent.
- Prompt: a system message fixes the audience (age band), simple words,
  120–180 words, no title, a small lesson at the end. The user message is
  the user's own idea if given, else the topic; plus the hero's name.
- Files: `examples/बोली/मुख्य.ra` (tabs, key screen), `साझा.ra` (shared
  state, colours, API helpers, speak), `बोल.ra` (the TTS screen and voice
  cloning, moved from `बोली.ra`), `कथा.ra` (the new tab). Shared state lives
  in `साझा.अवस्था`, one object for all tabs (checked: modules load once).
- Playback ownership: `साझा.अवस्था.बजाउने` names the tab that started the
  sound, so only that tab's round button turns into ■.

## रूप additions

- `ट्याबहरू(वस्तुहरू, छानिएको, काम)`: a bottom tab bar; वस्तुहरू is a list
  of `{नाम, प्रतीक}`; `काम(क्रम)` gets the tapped index. `--tap` by नाम.
- Icons: किताब (book), बोली (record voice over), फेरि_बनाउ (autorenew).
- Multi-file APKs: `build-android.sh` accepts a folder; every `.ra` in it is
  built in and unpacked to the app's folder at start, so `"./x.ra" ल्याउ`
  works on Android. `मुख्य.ra` is the entry.
