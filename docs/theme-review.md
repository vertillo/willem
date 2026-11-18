# Temi e revisione UX di willem

Apri [l’anteprima interattiva](http://127.0.0.1:1846/theme-preview.html) con il prototipo avviato e accedi con `demo`. Il selettore cambia tema sulla schermata aperta, anche con una bozza in modifica. Il pulsante con sole e luna cambia la modalità. **Brutalism (current)** offre il riferimento visivo. Bozze, cronologia e preferenze dell’anteprima restano nella sessione della scheda.

| Tema | Direzione | Dove rende meglio |
| --- | --- | --- |
| **Archive** | Titoli serif, superfici avorio e terracotta in light, toni bruni e corallo in dark. Angoli quasi squadrati e ombre leggere. | Sfogliare la collezione e leggere album e metadati con un carattere editoriale. |
| **Studio** | Sans di sistema, accento blu, griglia più leggera e angoli morbidi. | Revisione quotidiana. L’accento distingue l’azione principale, mentre selezione e stati restano leggibili nella tabella. |
| **Console** | Titoli e intestazioni monospazio, superfici verdi desaturate, accento menta, angoli retti e superfici piatte. | Sessioni lunghe di tagging e interventi in blocco, con una gerarchia da strumento di lavoro. |

Sceglierei **Studio** per l’uso quotidiano. È la variante che riduce maggiormente il peso della griglia conservando un accento netto per le azioni. La ricerca di `ui-ux-pro-max` ha orientato le proposte verso una griglia funzionale e ha guidato i controlli su contrasto, navigazione da tastiera e tabella su mobile.

## App esaminata

- `prototype/package.json` e il lockfile fissano Svelte **5.57.3**, Vite **8.3.8** e `@sveltejs/vite-plugin-svelte` **7.3.1**. Gli stili sono in CSS nativo, con variabili, media query e container query.
- L’entry `/` monta `App.svelte`. Inbox, Music library, History e Settings sono viste nello stato dell’app. L’editor si apre nella vista elenco e la conferma passa a `Preview.svelte`. La pagina usa la cronologia del browser per ripristinare la navigazione. `/?scale=100000` apre la vista di carico in sola lettura.
- `Library.svelte`, `Editor.svelte`, `Preview.svelte`, `History.svelte` e `Settings.svelte` compongono le schermate. `Artwork.svelte` e `Icon.svelte` sono condivisi. `app.css` contiene gli stili delle interfacce e importa `tokens.css`, che usa `data-theme` per le varianti light e dark.
- I token effettivi del branch di partenza descrivono il Brutalism. `DESIGN.md` documenta ancora Argento. I temi in anteprima prendono come riferimento i token effettivi e aggiungono variazioni limitate a colore, tipografia, bordi, angoli e ombre.

## Cosa cambierei nella UX

1. **Spiegare i blocchi nella tabella mobile.** Nell’Inbox, a 375 px, la colonna Status viene nascosta e rimane solo l’etichetta `Blocked`. Mostrerei un motivo breve sotto il titolo, per esempio `Missing artist`, e conserverei la spiegazione completa nell’editor. Si può così capire quale riga affrontare prima di aprirla.
2. **Portare in alto le differenze nella schermata di conferma.** `Review move` e `Review changes` mostrano tutti i campi di ogni traccia e distinguono quelli modificati con uno sfondo. Mostrerei prima i soli campi variati, inclusi nome e destinazione, con un controllo per espandere il confronto completo. Il conteggio di tracce approvabili, pronte e bloccate resterebbe visibile.
3. **Aumentare lo spazio per le prime tracce su telefono.** L’intestazione, i filtri, la barra di selezione e `Review move` precedono la tabella anche con zero selezioni. Compatterei l’intestazione e mostrerei il pulsante nella barra quando c’è una selezione, mantenendo sempre disponibile `Select all results`.
4. **Dare coerenza alla navigazione mobile.** A 375 px Inbox e Library hanno etichette visibili, mentre History e Settings mostrano solo icone. Proverei quattro etichette brevi e `aria-current` per tutte le viste, così la destinazione attiva è riconoscibile anche tramite tecnologie assistive.

Terrei il ritorno dall’anteprima all’editor, il conteggio delle tracce selezionate fuori filtro e il riepilogo prima di confermare. Le proposte UX richiedono una revisione a parte del flusso e restano qui come raccomandazioni.
