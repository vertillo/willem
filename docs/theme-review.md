# Temi e revisione UX di willem

Apri [l’anteprima interattiva](http://127.0.0.1:1846/theme-preview.html) con il prototipo avviato e accedi con `demo`. Studio è il tema iniziale. Il selettore cambia tema sulla schermata aperta, anche con una bozza in modifica. Il pulsante con sole e luna cambia la modalità. Bozze, cronologia e preferenze dell’anteprima restano nella sessione della scheda.

Il prototipo su `/` usa On Air Acid Mint con **Sections and actions**. Il selettore dei temi è disponibile nella pagina di confronto.

| Tema | Direzione | Dove rende meglio |
| --- | --- | --- |
| **Studio** | Filtri a pillola, tabella sollevata e comandi testuali per traccia. Blu e lilla in light. Grafite neutra e lilla in dark. | Revisione quotidiana, con accenti netti per azioni, selezione e scheda della traccia. |
| **Hi-Fi** | Finitura satinata, pulsanti in rilievo e filtri incassati. L’ambra indica le azioni principali e il verde petrolio evidenzia il pannello della sezione. | Sessioni di tagging in cui servono confini visivi più netti fra azioni, filtri e dati. |
| **Canopy** | Superfici crema, forme organiche, copertine circolari e accenti salvia e rame. In dark usa superfici opache e verde chiaro. | Consultazione della collezione e sessioni lunghe, con una palette calda e poco contrasto fra superfici adiacenti. |
| **Label** | Bande lilla e pesca ispirate alle etichette discografiche, su superfici neutre con accenti bacca. In dark usa prugna e rosa. | Metadati e copertine, con sezioni riconoscibili grazie alla grafica e azioni facili da individuare. |
| **On Air** | Titoli più grandi, intestazioni con cerchi ispirati ai solchi di un disco e controlli a pillola. Cinque palette in light e dark. | Un look da piattaforma musicale, con intensità del colore regolabile per la consultazione e l’editing. |

La disposizione è la stessa per tutte le proposte. Il colore si concentra su titoli di sezione, navigazione attiva, azioni e schede dell’editor. Lo sfondo della tabella e quello dei campi restano tranquilli. La ricerca di `ui-ux-pro-max` ha guidato le direzioni visive e i controlli su contrasto, tastiera e tabella su mobile.

### On Air

Il selettore raggruppa **Acid** (lime e menta), **Lime Tonic** (lime, oliva tenue e neutri caldi), **Ultraviolet** (orchidea e viola elettrico), **Tangerine** (arancio e corallo) e **Tidal** (ciano e blu). Per confrontare Acid e Lime Tonic, usa **Sections and actions**. Entrambe conservano lo stesso lime sulle azioni principali. In Lime Tonic, la riga selezionata e la scheda con copertina, titolo e artista in **Edit metadata** condividono lo stesso neutro leggermente olivastro.

Ogni palette funziona in light e dark e offre tre distribuzioni del colore:

- **Actions only** concentra il colore sulle azioni principali e sui controlli attivi.
- **Sections and actions** lo estende all’intestazione, alla scheda della traccia e alla selezione.
- **Navigation and surfaces** tinge anche la navigazione e le superfici del workspace.

Il gruppo **On Air · Acid — Selection colors** confronta sei tinte con **Sections and actions** fisso. Graphite è un grigio neutro, Stone un grigio caldo, Olive un verde tenue, Mint un verde acqua, Slate un blu-grigio e Mauve un violetto-grigio. Seleziona una traccia e apri **Edit metadata** per passare da una tinta all’altra. La tinta si applica a tutti gli sfondi di selezione, compreso il confronto delle modifiche, mentre il lime delle azioni e la scheda copertina seguono la palette Acid.

## App esaminata

Questa sezione e le raccomandazioni successive registrano la revisione del prototipo. Per i comportamenti correnti consulta il [sistema di design](../DESIGN.md) e la [guida al prototipo](../prototype/README.md).

- `prototype/package.json` e il lockfile fissano Svelte **5.57.3**, Vite **8.3.8** e `@sveltejs/vite-plugin-svelte` **7.3.1**. Gli stili sono in CSS nativo, con variabili, media query e container query.
- L’entry `/` monta `App.svelte`. Inbox, Music library, History e Settings sono viste nello stato dell’app. L’editor si apre nella vista elenco e la conferma passa a `Preview.svelte`. La pagina usa la cronologia del browser per ripristinare la navigazione. `/?scale=100000` apre la vista di carico in sola lettura.
- `Library.svelte`, `Editor.svelte`, `Preview.svelte`, `History.svelte` e `Settings.svelte` compongono le schermate. `Artwork.svelte` e `Icon.svelte` sono condivisi. `app.css` contiene gli stili delle interfacce e importa `tokens.css`, che usa `data-theme` per le varianti light e dark.
- Il foglio base fornisce i token semantici condivisi. On Air ridefinisce la presentazione di navigazione, filtri, tabelle e pannelli. `DESIGN.md` descrive il tema attivo nel prototipo. Le proposte usano la stessa struttura Svelte e la stessa logica di tagging.

## Cosa cambierei nella UX

1. **Spiegare i blocchi nella tabella mobile.** Nell’Inbox, a 375 px, la colonna Status viene nascosta e rimane solo l’etichetta `Blocked`. Mostrerei un motivo breve sotto il titolo, per esempio `Missing artist`, e conserverei la spiegazione completa nell’editor. Si può così capire quale riga affrontare prima di aprirla.
2. **Portare in alto le differenze nella schermata di conferma.** `Review move` e `Review changes` mostrano tutti i campi di ogni traccia e distinguono quelli modificati con uno sfondo. Mostrerei prima i soli campi variati, inclusi nome e destinazione, con un controllo per espandere il confronto completo. Il conteggio di tracce approvabili, pronte e bloccate resterebbe visibile.
3. **Aumentare lo spazio per le prime tracce su telefono.** L’intestazione, i filtri, la barra di selezione e `Review move` precedono la tabella anche con zero selezioni. Compatterei l’intestazione e mostrerei il pulsante nella barra quando c’è una selezione, mantenendo sempre disponibile `Select all results`.
4. **Dare coerenza alla navigazione mobile.** A 375 px Inbox e Library hanno etichette visibili, mentre History e Settings mostrano solo icone. Proverei quattro etichette brevi e `aria-current` per tutte le viste, così la destinazione attiva è riconoscibile anche tramite tecnologie assistive.

Terrei il ritorno dall’anteprima all’editor, il conteggio delle tracce selezionate fuori filtro e il riepilogo prima di confermare. Le proposte UX richiedono una revisione a parte del flusso e restano qui come raccomandazioni.
