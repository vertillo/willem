# Istruzioni per gli agenti

## Progettazione e revisione UI/UX

Usa la skill Impeccable per progettare, modificare o rivedere la UI/UX di Willem. Parti da `PRODUCT.md`, `DESIGN.md` (mappa sintetica), `.impeccable/design-full.md` (dettaglio del design system) e dalle schede delle superfici in `.impeccable/surfaces/`. Verifica nel browser le viste interessate in light e dark, su desktop e telefono. Per le modifiche che aggiungono, rimuovono o spostano elementi, descrivi cosa cambia sullo schermo.

## Sincronizzazione della documentazione

Ogni modifica al comportamento, alla UI, alle API, alla configurazione o alla distribuzione deve aggiornare nello stesso intervento tutta la documentazione corrente che la descrive. Prima della consegna, confronta guide, etichette, esempi, comandi e limiti con l'implementazione. Aggiorna anche i riferimenti incrociati e verifica i file generati. Per il sistema di design, aggiorna insieme `.impeccable/design-full.md`, la mappa in `DESIGN.md`, `.impeccable/design.json` e le schede delle superfici interessate. Registra in specifiche e piani correnti le decisioni e le verifiche effettive. Conserva piani, specifiche e resoconti storici come documenti della loro data e indica quale guida corrente consultare quando necessario.

## Chiusura di Chrome MCP

Al termine di ogni sviluppo, prima di consegnare, chiudi tutte le istanze di Chrome avviate tramite MCP per quel lavoro, incluse quelle avviate dagli agenti delegati. Verifica che i relativi processi browser siano terminati. Se la chiusura delle schede lascia il browser aperto, termina l'istanza dedicata tramite il meccanismo di avvio o il suo processo identificato. Lascia aperti i browser personali e le istanze appartenenti ad altri lavori.
