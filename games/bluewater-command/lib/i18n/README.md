# Game languages

Korean is the default. The six selectable translations are `en-GB`, `es-ES`,
`ja-JP`, `zh-CN`, `de-DE`, and `fr-FR`. The validated `bluewater-language`
cookie supplies the initial server-rendered language; changing the selector
updates the current React context, document language, and preference immediately.
Browser storage restores the preference after hydration if embedded-browser
cookie restrictions prevent the server from receiving it.

`catalogue.json` rows contain the Korean source followed by those six translations
in the order above. `{0}`, `{1}`, etc. preserve and can reorder dynamic values.
`proper-names.json` supplies international spellings for ships and fictional
officers. Display names never replace canonical IDs or names in game saves.

Game components wrap their rendered output in `Localised`. It translates text and
display properties while retaining child positions, keys, refs, input values,
handlers, and data properties. Put `translate="no"` on player-authored names and
room titles. New user-interface strings need a catalogue row in all six languages.
For canvas labels and notifications, call `translate` with the current locale.
Date and number formatting uses the selected locale; operation reset times retain
their existing Asia/Seoul time zone.

Run `node scripts/check-languages.cjs` to check all seven languages across normal
and sandbox screens, message placeholders, preserved game data and component
identity, translated searches, and preference persistence. It also rejects
untranslated Korean in the rendered interface and accessibility labels, excluding
the native language names in the selector.
