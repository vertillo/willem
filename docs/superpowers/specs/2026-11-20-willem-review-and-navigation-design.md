# Revisione dei metadati, navigazione e ricerca in Willem

## Obiettivo

Rendere chiaro cosa è stato salvato, approvato e spostato. Rendere raggiungibili con URL diretti le schermate di lavoro e mantenere fluida la tabella quando Willem viene usato via Tailscale. Correggere i casi Discogs e Deezer segnalati, chiarire gli errori dei cataloghi e usare un link Spotify per trovare una proposta di tag applicabile.

## Approcci

- **Scroll continuo con caricamento anticipato**, scelto dall’utente. La tabella mantiene le righe già ricevute, carica in anticipo quelle vicine e continua a renderizzare solo un intervallo limitato.
- **Pagine con Previous e Next.** Ogni pagina è stabile e richiede meno letture durante lo scroll, ma sfogliare molte tracce richiede più azioni.
- **Matching a partire da Spotify**, scelto dall’utente. Il link identifica il brano e Willem cerca una corrispondenza nei cataloghi abilitati che possono proporre tag. La scrittura permanente dei tag ricevuti direttamente da Spotify resta da verificare separatamente, perché i [termini per sviluppatori](https://developer.spotify.com/terms#section-iv-restrictions) includono i metadati tra i contenuti Spotify e ne limitano la conservazione. Un eventuale consenso o chiarimento applicabile va documentato prima di aggiungere quella funzione.

## Approvazione e modifica

- In Inbox, una traccia già approvata esplicitamente e ancora valida appare come `Approved · not moved`, anche nella sessione successiva. Una bozza salvata o un match selezionato senza approvazione non basta. Verificare il caso delle tracce già indicizzate, l’invalidazione al cambio della revisione o della bozza e il ritorno in Inbox dopo undo. Conservare le approvazioni pregresse valide.
- Le modifiche continuano a salvarsi automaticamente. Sostituire `Save & next` con `Next to review` nel flusso di revisione singola con più tracce selezionate. Prima di passare avanti, attendere il completamento del salvataggio. Il comando cerca più avanti nella selezione, salta le tracce approvate o non modificabili e segnala quando non ci sono altre tracce da rivedere. Le frecce continuano a sfogliare la selezione in ordine.
- Togliere `Match selected tracks as an album` dall’editor di produzione. Conservare `Edit album tags`, la modifica in blocco e la ricerca di singole tracce anche quando la fonte è un link a una pubblicazione.
- Mostrare album e durata della traccia locale nel riepilogo dell’editor, accanto alle informazioni già presenti. Indicare chiaramente i valori mancanti. Rinominare `Lock library` in `Sign out` anche per il pulsante compatto e conservarne il comportamento.

## URL

- Inbox, Music Library, Settings e History hanno URL propri. Assegnare URL distinti anche all’editor e alle anteprime, per esempio `/inbox/tracks/<id>/edit`, `/library/tracks/<id>/edit`, `/inbox/review-move/<id>` e `/library/review-changes/<id>`. Le schede dell’editor sono sezioni della stessa schermata.
- Apertura diretta, refresh e Avanti/Indietro devono risolvere la schermata a partire dall’URL, anche in una scheda nuova. Il server deve servire l’app su ciascun percorso riconosciuto. La cronologia locale può conservare contesto aggiuntivo come selezione, posizione e focus. Gli URL sono relativi all’origine in uso, compreso l’host Tailscale. Dopo il login si apre la destinazione richiesta.
- Usare l’ID dell’anteprima per riaprire la stessa revisione sui dati salvati. Se l’ID è assente, non più disponibile o appartiene a un’altra raccolta, mostrare un messaggio e un’azione per tornare alla raccolta di origine. Le normali verifiche di autorizzazione e validità continuano a precedere la conferma.

## Copertine

- In Review move mostrare sempre, affiancate, la cover effettivamente incorporata nel file corrente e la cover che sarà incorporata alla conferma. Distinguere i casi di cover conservata, sostituita, rimossa, assente o non caricabile. Per una sostituzione, usare la stessa immagine preparata per la scrittura, con i limiti già impostati.
- Riprodurre i casi con cover vecchia o mancante a partire da una cover incorporata, una caricata dall’utente e una scelta da Cover Art Archive. Un artwork presentato dal catalogo come riferimento non sostituisce la cover del file per il solo fatto di scegliere un match.
- Sostituire `Use this cover if permitted` con un’etichetta che dica che la cover viene aggiunta alla bozza per il file. Spiegare vicino al comando che la cover va usata con il permesso necessario.

## Cataloghi

- Accettare URL Discogs di release con prefisso di lingua e il suffisso del titolo, compreso `https://www.discogs.com/it/release/24857960-Badflite-Blue`. Mostrare vicino alla ricerca l’avanzamento e un esito visibile per link non supportato, fonte disabilitata o non configurata, errore della fonte e assenza di risultati. La configurazione del token resta a carico dell’installazione.
- Per la ricerca testuale Deezer, cercare anche tra gli album quando la ricerca tra le tracce Deezer non restituisce una corrispondenza utile. Aprire un numero limitato di release rilevanti, raccogliere le tracce e usare la classificazione esistente. Il caso di accettazione è `project one love is not enough`, che deve poter proporre `Love Is Not Enough` di Project One dalla release Deezer `1121323762`.
- Per MusicBrainz, distinguere nelle diagnosi timeout, limite temporaneo e altri errori della fonte, quando riconoscibili. Esporre un messaggio comprensibile con possibilità di riprovare, mantenendo disponibili i risultati degli altri cataloghi. Nei log registrare informazioni diagnostiche senza credenziali. I log attuali confermano richieste fallite e non permettono ancora di individuarne la causa.
- Da un link Spotify, mostrare il riferimento attribuito con link alla fonte e cercare la corrispondenza nei cataloghi che possono proporre tag. Usare un identificativo di registrazione condiviso se disponibile e supportato, oppure titolo, artista, release e durata per confrontare le proposte. L’utente vede la fonte effettiva dei tag, sceglie la proposta e approva prima della scrittura. Se la corrispondenza è ambigua, presentare le alternative senza preselezionarne una. Per un link a un album, l’unità di lavoro resta la singola traccia locale aperta.

## Tabella e verifica

- Misurare quando possibile il caricamento via Tailscale distinguendo i tempi delle righe da quelli delle copertine. Mantenere lo scroll continuo con un insieme limitato di righe in memoria, caricamento anticipato e un’altezza stabile delle righe in attesa. Una risposta superata da scroll, filtro o ordinamento non deve sostituire i dati correnti né riposizionare il cursore di scroll. Conservare posizione, selezione e focus al ritorno dall’editor quando la riga è ancora presente.
- Verificare scroll lento, scroll rapido, inversione di direzione, filtri e navigazione di ritorno con una raccolta di più schermate e latenza simulata. Ripetere sull’istanza via Tailscale se accessibile; registrare l’eventuale limite della verifica. Scegliere dimensioni del buffer e tempi di caricamento in base alle misure.
- Verificare bozze e approvazioni su file di prova attraverso salvataggio, nuova sessione, anteprima, spostamento e undo. Provare URL diretti in una nuova scheda, varianti di cover e risposte dei provider con dati controllati. Per i controlli live, separare gli esiti di Willem dalla disponibilità esterna dei cataloghi.

## Ordine

Stabilizzare approvazioni, URL e revisione delle cover. Sistemare editor e cataloghi, compreso il percorso dal link Spotify. Misurare e correggere la tabella, raccogliendo appena possibile una misura iniziale via Tailscale.
