# Notifiche, tabelle e anteprime delle cover in Willem

## Obiettivo

Rendere più rapide le azioni sulle tracce selezionate, adattare le colonne alla raccolta e ritrovare l’esito delle operazioni asincrone anche da un altro dispositivo. Le etichette dell’interfaccia restano in inglese. Il lavoro riguarda Willem in produzione e i componenti condivisi applicabili al prototipo.

## Approcci

- Per le notifiche abbiamo considerato toast, uno storico nel browser e uno storico condiviso. L’utente ha scelto toast per le conferme rapide e uno storico condiviso per gli esiti delle operazioni, con un contatore. La proposta tecnica è riusare gli esiti persistenti dei job e salvare sul server lo stato di lettura. Uno storico alimentato dal browser dipenderebbe da una scheda aperta durante il completamento e mostrerebbe stati diversi sui vari dispositivi.
- Per le azioni di gruppo abbiamo considerato il menu nell’intestazione e i pulsanti nella barra sopra la tabella. L’utente ha scelto la barra con i pulsanti diretti, seguiti dal riepilogo compatto. Così le azioni sono raggiungibili con un clic e mantengono la loro posizione al cambiare del conteggio.

## Notifiche

- Mostrare un toast per le conferme rapide come `Settings saved.` e `Default settings restored.`. Il toast è accessibile, si può chiudere e scompare da solo. Gli errori correggibili sul posto e i controlli di avanzamento e annullamento restano accanto all’operazione.
- Aggiungere **Notifications** alla navigazione, disponibile anche da telefono. Mostrare gli esiti terminali di scansioni, ricerche che coinvolgono almeno due tracce e spostamenti verso Music Library, compresi fallimenti, esiti parziali e annullamenti. Mostrare tipo, stato, orario locale e il dettaglio utile già disponibile. Per gli spostamenti, usare il collegamento a History quando i dettagli sono presenti. Conferme rapide e ricerche per una singola traccia rimangono nei rispettivi flussi. Anche `Find matches` con una sola traccia selezionata rientra in questa regola.
- Mostrare gli esiti dal più recente. Un esito compare una volta per job anche dopo un riavvio o se nessuna scheda era aperta. Per l’introduzione della funzione, iniziare a contare gli esiti registrati dopo l’aggiornamento. La lettura dello storico è paginabile.
- Usare il contatore per le notifiche non lette e nasconderlo a zero. La proposta è segnare come letti, all’apertura della sezione, gli esiti disponibili in quel momento. Quelli che arrivano dopo restano nuovi. Il contatore e lo stato di lettura si aggiornano fra browser al successivo aggiornamento dei dati. I dettagli restano consultabili dopo la lettura.

## Tabelle e azioni

- Inbox e Music Library permettono di ridimensionare le colonne dati dalle intestazioni con puntatore e tastiera, senza attivare l’ordinamento. Conservare le larghezze separatamente per raccolta nello stesso browser, anche dopo la riapertura. Usare larghezze minime leggibili e mantenere lo scorrimento orizzontale. Le larghezze dei controlli di selezione e delle azioni di riga restano gestite dalla tabella.
- In Music Library, **Added to library** mostra data, ore e minuti nel fuso del browser. Ordinamento sul timestamp originale e `—` per valori sconosciuti. **Added** nell’Inbox conserva la data attuale.
- Ripristinare **Find matches**, **Edit selected** e, in Inbox, **Review move** sopra la tabella. Rendere disponibile anche **Clear selection** per svuotare l’intera selezione. Dopo i pulsanti mostrare `12 selected · 3 outside current filter`, con il dettaglio fuori filtro solo quando serve. Su schermi stretti il riepilogo può andare su una seconda riga. Nell’intestazione resta la checkbox a tre stati, che agisce sull’intero risultato del filtro corrente. La selezione resta associata agli ID anche con filtri e ordinamento diversi. Le azioni di gruppo agiscono sull’intera selezione.
- **Edit track** apre la traccia nella scheda di modifica senza avviare una ricerca. **Find match** apre l’editor e cerca solo per la riga cliccata. Se quella riga fa parte di una selezione, l’editor conserva la navigazione della selezione. Nell’Inbox, la freccia destra passa alla traccia successiva selezionata e **Next to review** salta alla successiva traccia selezionata con stato **Needs review**.

## Cover MusicBrainz

- Usare «Where Legends Rise» come caso segnalato. Identificare il candidato MusicBrainz e confrontare la risposta della miniatura con quella del popup prima di scegliere la correzione. Nel popup preferire l’immagine più grande disponibile e usare la miniatura se la versione più grande fallisce. Se nessuna è disponibile, mostrare un errore leggibile nel popup. Conservare i controlli server su destinazioni, redirect e dimensioni.

## Verifica

- Verificare che una conferma rapida mostri il toast, e che gli esiti delle operazioni si ritrovino da due browser, anche dopo refresh o riavvio e dopo la lettura. Coprire notifiche contemporanee, annullamenti e fallimenti parziali.
- Verificare in entrambe le raccolte larghezze dopo riapertura, comportamento con tastiera, ordinamento, selezioni fuori filtro, pulsanti di gruppo e azioni di riga. Verificare la data di una traccia spostata cambiando il fuso orario del browser.
- Riprodurre il difetto con il candidato segnalato quando disponibile. Verificare con risposte controllate il popup con originale, miniatura di riserva e doppio errore. Chiudere eventuali istanze Chrome MCP dedicate secondo le istruzioni del progetto.
