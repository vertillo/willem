# Istruzioni per gli agenti

## Progettazione e revisione UI/UX

Usa la skill Impeccable per progettare, modificare o rivedere la UI/UX di Willem. Parti da `PRODUCT.md`, `DESIGN.md` (mappa sintetica), `.impeccable/design-full.md` (dettaglio del design system) e dalle schede delle superfici in `.impeccable/surfaces/`. Verifica nel browser le viste interessate in light e dark, su desktop e telefono. Per le modifiche che aggiungono, rimuovono o spostano elementi, descrivi cosa cambia sullo schermo.

## Verifiche nel browser

Delega le verifiche nel browser all'agente `browser-tester`, indicando URL, casi da provare, viewport e temi. Avvia e ferma tu l'applicazione: l'agente la prova, salva le eventuali prove in `.impeccable/review/` e non modifica il codice. Chiedi schermate solo quando cambia qualcosa di visibile, quando serve la revisione di Impeccable o come prova di un fallimento; per flussi, tastiera, console e rete basta l'esito PASS/FAIL. Quando ci sono schermate, controllale prima di considerare superata la verifica.

## Sincronizzazione della documentazione

Ogni modifica al comportamento, alla UI, alle API, alla configurazione o alla distribuzione deve aggiornare nello stesso intervento tutta la documentazione corrente che la descrive. Prima della consegna, confronta guide, etichette, esempi, comandi e limiti con l'implementazione. Aggiorna anche i riferimenti incrociati e verifica i file generati. Per il sistema di design, aggiorna insieme `.impeccable/design-full.md`, la mappa in `DESIGN.md`, `.impeccable/design.json` e le schede delle superfici interessate. Registra in specifiche e piani correnti le decisioni e le verifiche effettive. Conserva piani, specifiche e resoconti storici come documenti della loro data e indica quale guida corrente consultare quando necessario.

## Chiusura di Chrome MCP

Al termine di ogni sviluppo, prima di consegnare, chiudi tutte le istanze di Chrome avviate tramite MCP per quel lavoro, incluse quelle avviate dagli agenti delegati. Verifica che i relativi processi browser siano terminati. Se la chiusura delle schede lascia il browser aperto, termina l'istanza dedicata tramite il meccanismo di avvio o il suo processo identificato. Lascia aperti i browser personali e le istanze appartenenti ad altri lavori.

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

When the user types `/graphify`, use the installed graphify skill or instructions before doing anything else.

Rules:
- When graphify-out/graph.json exists, use the graph before your first grep, search or source-file read for a codebase question, and put this rule in every subagent prompt that explores code. For a precise structural lookup, run a terse `file:line` command — `graphify def NAME`, `graphify callers NAME` / `graphify callees NAME` (add `--depth 3` for callers of callers), `graphify chain FROM TO`, `graphify importers FILE`, `graphify tests NAME`, or `graphify outline FILE`; `callers` already cross-checks with rg, so do not grep again to confirm. Use `graphify query "<question>"` for a broad question about how a feature spans files. Read raw files only for the lines these commands point to. Use `graphify path "<A>" "<B>"` for relationships and `graphify explain "<concept>"` for focused concepts. When the answer is under a Markdown heading, `graphify section "<heading>"` prints that section's text, so the .md need not be opened. These return a scoped subgraph, usually much smaller than GRAPH_REPORT.md or raw grep output.
- Dirty graphify-out/ files are expected after hooks or incremental updates; dirty graph files are not a reason to skip graphify. Only skip graphify if the task is about stale or incorrect graph output, or the user explicitly says not to use it.
- If graphify-out/wiki/index.md exists, use it for broad navigation instead of raw source browsing.
- Read graphify-out/GRAPH_REPORT.md only for broad architecture review or when query/path/explain do not surface enough context.
- After modifying code, run `graphify update .` to keep the graph current (AST-only, no API cost).
- A committed graphify-out/graph.json is rewritten whole on every build, so a large diff to it in a pull request is expected. Do not flag it as churn or suggest skipping the graph rebuild or its hooks.
- Before delivering a change that significantly alters docs, specs, plans, design files or architecture, run the graphify skill as `/graphify . --update` without asking: `graphify update .` and the git hooks only refresh code. Skip it for minor edits. Do not transcribe the audio fixtures.
