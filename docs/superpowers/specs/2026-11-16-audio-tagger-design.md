# willem — applicazione self hosted per il tagging audio

Stato: approvato dall'utente per il prototipo, con UI in inglese. L'implementazione reale richiede la successiva approvazione delle specifiche riviste. Nome del progetto: willem.

## 1. Intento e risultato atteso

Un'app personale leggera per correggere circa 100.000 tracce da browser desktop e telefono. Mostra i file, cerca i metadati, propone un match, consente correzioni manuali e applica tag, cover, rinomina e spostamento in bulk. L'utente mantiene il controllo delle scritture.

Il riferimento è il motore di similarità di beets, di cui si porterà fedelmente la logica in Go, con test di confronto contro una versione fissata. Non si realizza un catalogo musicale, un player o un server di streaming.

Prima di implementare il prodotto reale verrà costruito un prototipo interattivo con dati simulati. Le correzioni emerse aggiorneranno questo documento; il piano dell'implementazione finale seguirà l'approvazione delle specifiche riviste.

## 2. Decisioni confermate

- Linux su mini PC, esecuzione tramite Docker Compose.
- Un servizio Go, SQLite, UI Svelte incorporata come asset statici.
- Priorità a bassi consumi di RAM; nessun limite numerico promesso prima delle misure.
- Circa 100.000 tracce, raccolta eterogenea con album, singoli, compilation e bootleg.
- Formati popolari, inclusi MP3, FLAC e M4A.
- Fonti: MusicBrainz, Spotify, Deezer, Discogs; Spotify Premium disponibile.
- Fingerprint acustico, match suggerito, ricerca alternativa, modifica manuale dei tag.
- Copertine incorporate nei file; nessun file cover laterale nella libreria.
- Ingresso ricorsivo; destinazione piatta; formato di rinomina configurabile.
- Autenticazione, accesso remoto tramite endpoint già esistente.
- Operazioni bulk e undo persistente, storico fino a 5 GB con eliminazione automatica delle operazioni più vecchie.
- Log strutturati per Grafana/Loki.
- UI molto semplice, responsive e completamente utilizzabile da telefono; progettazione con impeccable.
- UI in inglese, inclusi etichette, pulsanti, messaggi di errore e testi del prototipo.
- Modalità light e dark, con scelta del tema ricordata nel browser.

## 3. Obiettivi, esclusioni e comportamenti da evitare

### Obiettivi

- Correggere pochi file oppure selezioni ampie senza caricare la libreria intera in memoria.
- Distinguere versione, artista, album e recording quando i dati disponibili lo consentono.
- Consentire un titolo personalizzato dopo un match, per esempio per un bootleg.
- Mostrare modifiche e destinazione prima della scrittura.
- Rendere osservabili risultati, errori e interruzioni.
- Recuperare una lavorazione interrotta e annullare le modifiche ancora coperte dallo storico.

### Esclusioni

Player, streaming, gestione playlist, utenti multipli, catalogo musicale avanzato, transcodifica, download degli audio, server MusicBrainz locale, stack Grafana/Loki incluso nel Compose. Le fonti richieste sono quattro: non è promessa l'integrazione di ogni piattaforma esistente.

### Errori inaccettabili

Sovrascrivere un file diverso, modificare l'audio codificato, perdere tag sconosciuti senza segnalarlo, applicare scritture senza conferma, confondere un punteggio di similarità con una probabilità statistica, presentare dati simulati come risultati reali.

## 4. Approcci considerati

1. **Un servizio Go con UI incorporata e SQLite — scelto dall'utente.** Minori componenti da distribuire e stato persistente in locale. Il motore lavora in background nello stesso servizio, con limiti di concorrenza.
2. **UI/API e motore in servizi separati.** Riavvii e limiti indipendenti, ma richiede più coordinamento e configurazione; non giustificato dall'uso personale.

Per la UI erano stati proposti HTML/CSS/JS senza framework. Dopo aver valutato editor, selezione bulk e gestione degli stati è stato scelto Svelte, compilato in file statici: il framework non richiede un server Node in esecuzione sul mini PC.

## 5. Scelte proposte dal progettista, da approvare con il documento

Queste sono proposte, non requisiti già espressi dall'utente:

- Tema iniziale coerente con la preferenza del sistema operativo, commutabile tra light e dark. Entrambi i temi hanno la stessa struttura.
- Un account locale con password, senza registrazione pubblica; HTTPS terminato dall'endpoint/reverse proxy esterno.
- Tagging sempre preceduto da anteprima e comando esplicito di applicazione; nessuna applicazione automatica basata sulla sola similarità.
- Fingerprint come fallback quando gli indizi non bastano, oppure su richiesta esplicita.
- Pattern iniziale `{artist} - {title}`, modificabile dall'utente. L'estensione originale è mantenuta automaticamente.
- I conflitti di nome richiedono correzione manuale nell'anteprima; nessuna sovrascrittura o aggiunta silenziosa di suffissi.
- Undo dall'ultima operazione applicata alla precedente, per evitare dipendenze ambigue tra più modifiche dello stesso file.
- Una lavorazione attiva per volta, con elaborazione dei file inizialmente seriale. Ricerche di rete hanno limiti separati per fonte.
- Scansione all'avvio e comando di nuova scansione; nessun file watcher necessario nella prima versione.
- Le impostazioni permettono di scegliere pattern e fonti; credenziali, directory montate e parametri operativi sono configurati fuori dal browser, senza esporre segreti alla UI.

## 6. File, scansione e destinazioni

Compose monta tre percorsi logici: ingresso, destinazione finale e dati persistenti dell'app. Ingresso e destinazione sono radici distinte e non sovrapposte. L'ingresso viene scandito ricorsivamente; gli spostamenti terminano sempre nella radice piatta di destinazione.

La UI elenca sia i file in ingresso sia quelli già elaborati nella destinazione, distinguendone lo stato. I file nella destinazione restano modificabili, anche con una successiva rinomina. L'indice SQLite serve a mostrare e processare i file, non aggiunge funzioni di catalogo.

La scansione aggiorna incrementalmente l'indice e ignora i file temporanei dell'app. Non segue symlink esterni alle radici. Identificativi interni sono usati per le operazioni; il client non può fornire percorsi arbitrari al filesystem.

Un pattern può usare artista, artista album, titolo, album, anno, numero traccia e disco. La validazione vieta separatori di directory, traversal e nomi vuoti. I campi mancanti e i nomi duplicati sono mostrati prima dell'applicazione. L'utente può correggere i tag o il nome proposto del singolo file.

L'estensione e il formato audio non vengono convertiti. Sottocartelle d'ingresso vuote non vengono eliminate automaticamente.

## 7. Tag e formati

Campi comuni iniziali: titolo, artisti, artista album, album, genere, data/anno, numero e totale tracce, numero e totale dischi, compositore, commento, compilation e copertina. Gli identificativi delle fonti sono salvati dove il formato lo consente. La mappatura precisa e il trattamento dei valori multipli vanno documentati per formato.

Un campo assente dalla fonte non cancella un valore esistente. La cancellazione manuale è un'azione esplicita. I tag non toccati, compresi quelli non esposti dall'editor, devono essere preservati.

MP3, FLAC e M4A sono formati obbligatori per la prima implementazione reale. Ogg Vorbis, Opus, WAV e AIFF sono la matrice aggiuntiva proposta da validare, non supporto in scrittura già dimostrato. Un formato non verificato può essere elencato ma non scritto; la UI ne esplicita il motivo. L'accettazione finale della matrice avviene prima di implementare il motore reale, dopo la verifica delle librerie.

Le cover possono provenire dal match o da un caricamento manuale. Sono validate per tipo, dimensioni e dimensione del file. L'anteprima rende visibile la cover precedente e quella proposta. Nessuna immagine laterale è generata nella libreria; cache e immagini necessarie all'undo possono esistere nella directory interna dei dati.

## 8. Ricerca, fonti e similarità

### Ricerca dei candidati

Indizi iniziali: tag, durata, nome file, cartella, identificativi presenti e, quando necessario o richiesto, impronta acustica. La sola ricerca non scrive né sposta file.

Per album plausibili viene proposta una modalità album con abbinamento delle tracce, utile anche con tracce mancanti o extra; per raccolte miste è disponibile la modalità singoli. L'utente può cambiare il raggruppamento prima di applicare. Una selezione bulk non deve diventare implicitamente un unico album.

Il primo candidato è preselezionato come proposta. La UI mostra fonte, score, durata, versione/disambiguazione e principali differenze. Ricerca testuale e selezione di un candidato alternativo restano sempre disponibili. I risultati vengono normalizzati; registrazioni e release diverse non sono fuse solo perché condividono titolo e artista.

Il fingerprint suggerisce un'identità audio, ma non dimostra l'edizione o la cover corretta. Un risultato può essere assente, ambiguo o riferito all'originale di un bootleg.

### Porting beets

Prima del porting si fissa un commit/versione upstream e si registrano licenza e attribuzioni. Si includono normalizzazione, distanza testuale, pesi e penalità, durata, soglie di raccomandazione, ranking e assegnamento delle tracce agli album pertinenti al core. Non si promette la parità di tutti i plugin beets.

Un harness offline produce risultati di riferimento beets su fixture condivise e li confronta con Go: componenti della distanza, score entro tolleranza documentata, ranking non ambiguo e mapping di album. I casi includono Unicode, featuring, punteggiatura, remix/live, tag mancanti, durate diverse, compilation, album incompleti e pareggi. I pareggi equivalenti non impongono un unico mapping senza una regola esplicita. Le normalizzazioni delle fonti sono verificate separatamente dal core.

Python/beets può esistere soltanto nella verifica di sviluppo, non come motore di produzione.

### Disponibilità delle fonti

| Fonte | Stato e requisito |
| --- | --- |
| MusicBrainz | Ricerca pubblica; identificazione User-Agent e limite di un accesso al secondo. Rate limiter condiviso da tutte le lavorazioni. |
| Spotify | Integrazione soggetta ai requisiti e agli endpoint disponibili per la modalità sviluppo; Premium confermato dall'utente. Credenziali e accesso effettivo non ancora testati. |
| Deezer | Fonte richiesta; accesso effettivo e possibilità di registrare/usare un'app da verificare con documentazione ufficiale e prova dedicata. |
| Discogs | Fonte richiesta; modalità di autenticazione, ricerca, limiti e accesso immagini da verificare e testare. |
| Fingerprint/cover | Scelta proposta: Chromaprint/AcoustID e Cover Art Archive dove appropriato. Requisiti, chiavi e copertura da verificare nel piano del motore reale. |

Una fonte non configurata o non disponibile è indicata chiaramente. La ricerca continua sulle altre fonti; non si usano scraping o API private come sostituti impliciti. Un problema di fattibilità di una fonte richiesta torna all'utente come modifica della specifica, non come esclusione silenziosa.

Timeout, retry limitati con backoff, rispetto di Retry-After e cache con durata e limiti conformi alla singola fonte. Le cover non sono caricate tutte in RAM. Non viene promessa una ricerca completa sulle quattro fonti per tutte le 100.000 tracce in tempi brevi.

## 9. Flusso UI e modifica bulk

Superficie principale operativa: ricerca, filtri essenziali, elenco paginato e selezione. Nessuna dashboard ornamentale. Stato di scansione/lavorazione e accesso allo storico restano raggiungibili.

1. **Scegliere i file.** Filtri per ingresso/destinazione, formato e stato; ricerca per titolo, artista, album e nome file. Selezione della pagina o di tutti i risultati filtrati, con conteggio e ambito espliciti.
2. **Cercare i match.** Lavorazione in background con progresso, cancellazione e risultato per file/gruppo album. Un errore di una fonte non annulla gli altri risultati.
3. **Rivedere.** Candidato suggerito, ricerca alternativa e confronto fra valori correnti e proposti. Nessun match obbligatorio: è possibile correggere manualmente un file.
4. **Modificare.** Le modifiche manuali prevalgono sui dati del match. Cambiare candidato non deve cancellarle senza una scelta esplicita. Nell'editor bulk i valori diversi sono indicati come misti; un campo non toccato resta invariato su ciascun file. Il match di una traccia non viene copiato per errore su tutte le altre.
5. **Controllare l'anteprima.** Tag, cover, nome e percorso finale; errori, conflitti e file esclusi. Conferma esplicita della selezione effettivamente applicabile.
6. **Applicare.** Avanzamento persistente, esito per file, possibilità di arrestare prima del file successivo. Gli aggiornamenti già completati restano visibili e annullabili.
7. **Annullare.** Storico con operazioni riuscite/parziali, conteggi, occupazione e disponibilità dell'undo. Ripristino dall'ultima operazione prima di procedere alle precedenti.

Le ricerche in background non dipendono dalla scheda aperta; dopo login/ricaricamento viene mostrata la lavorazione attuale. Il prototipo può simulare la persistenza nel browser, dichiarandone i limiti.

### Telefono e accessibilità

Su desktop elenco ed editor possono essere affiancati. Sul telefono l'editor occupa una vista dedicata, mantenendo la selezione al ritorno. Le azioni bulk rimangono raggiungibili con touch senza sovrapporsi ai contenuti o alla tastiera. Nessun flusso richiede hover o trascinamento.

Navigazione da tastiera, focus visibile, etichette, contrasto e messaggi di errore associati ai campi. I test del prototipo coprono almeno 360, 390, 768 e 1440 px; responsive non significa rimpicciolire una tabella desktop.

## 10. Scrittura sicura, spostamento e undo

Una conferma bulk crea una lavorazione persistente e un piano per file. Nessuna transazione SQLite è presentata come transazione atomica sul filesystem: il recupero deve riconciliare i passaggi effettivamente completati.

Prima di ogni mutazione si verificano identità e versione del file rispetto all'anteprima, destinazione libera e snapshot undo durabile. Scritture atomiche quando disponibili; scrittura temporanea, lettura di verifica e aggiornamento del journal proteggono da interruzioni. Le operazioni non sovrascrivono destinazioni già occupate, comprese quelle create dopo l'anteprima.

Tra filesystem diversi si copia in un temporaneo di destinazione, si verifica e si rimuove la sorgente solo dopo il completamento sicuro. Una copia temporanea integrale del file può quindi essere necessaria: non è uno storico di backup e non rientra nella quota undo, ma richiede spazio libero. Il file audio codificato non viene transcodificato o modificato. La strategia concreta di verifica viene fissata dopo lo spike dei formati.

Lo storico conserva dati precedenti sufficienti per ripristinare tag, tag sconosciuti coinvolti e cover, oltre a nomi, percorsi e stato delle operazioni. Un semplice elenco di comandi non basta. Non conserva copie complete degli audio; non promette identità byte per byte dell'intero contenitore dopo un undo.

Quota dello storico: 5 GB decimali, comprendenti snapshot, cover e journal attribuibili all'undo; indice generale, log e temporanei sono separati. La quota deve essere prenotata prima di modificare i file del batch. Si eliminano solo batch più vecchi conclusi e non necessari a un recupero, come unità intere. Se il batch da solo supera la quota, si ferma prima della prima mutazione e si chiede di ridurre la selezione. La preflight deve essere progressiva e non caricare tutti gli snapshot in RAM.

Snapshot non sono una copia dell'audio: se un file viene cancellato o alterato esternamente l'undo può essere impossibile. I conflitti sono mostrati, mai risolti sovrascrivendo automaticamente. Se il vecchio percorso è occupato, il ripristino è bloccato per quel file. L'app ricostruisce lo stato dopo un crash e distingue completato, da riprovare e conflitto, senza doppie applicazioni.

## 11. Autenticazione e confini

Proposta: credenziale iniziale configurata dall'amministratore, password salvata come hash robusto, sessioni con cookie HttpOnly e Secure in HTTPS, scadenza e logout. Protezione CSRF, limiti ai tentativi di login e verifica dell'origine per le mutazioni. Nessuna registrazione pubblica.

L'endpoint esistente deve fornire HTTPS; la presenza e configurazione reale del reverse proxy restano da verificare per il deployment. Header inoltrati accettati solo dai proxy fidati. Tutte le API e le risorse relative alla libreria richiedono autenticazione. Credenziali delle fonti restano nel backend e non entrano in log, bundle o risposte della UI.

Download cover e upload sono confini non fidati: URL e redirect controllati, protezione da accessi a reti interne, timeout e limiti di dimensione. Le API filesystem risolvono gli ID dentro le radici autorizzate e verificano traversal/symlink anche al momento dell'operazione.

## 12. Risorse e persistenza

SQLite conserva indice minimo, impostazioni non segrete, lavorazioni, piani di modifica, risultati necessari alla revisione e journal. Le cover/snapshot più grandi possono stare in blob su disco con riferimento consistente.

La UI richiede pagine limitate; nessun endpoint restituisce tutte le 100.000 righe. Selezionare tutti i risultati crea uno scope sul backend, non scarica 100.000 ID nel browser. Al lancio di una lavorazione lo scope diventa una selezione stabile persistita; i nuovi file non entrano in un batch già confermato.

Scansione, preflight e applicazione usano iterazione limitata e buffer piccoli. Aggiornamenti di progresso aggregati non producono una richiesta o un render per ogni frame audio. Le cache hanno un limite esplicito.

Come obiettivo provvisorio del progettista, da misurare e non promettere: servizio entro 256 MiB a riposo dopo aver indicizzato 100.000 righe sintetiche, entro 512 MiB durante una lavorazione seriale su campioni reali; memoria dei processi ausiliari inclusa nella misura del container. Se la misura fallisce, si corregge o si presenta il risultato prima di accettare il motore reale. Hardware e dimensioni dei file della prova vengono registrati.

## 13. Log per Loki/Grafana

JSON line su stdout, con schema stabile: timestamp, level, event, operation_id, batch_id, file_id, provider, stage, duration_ms, outcome, error_code, retryable e contatori pertinenti. I campi non pertinenti sono omessi. Messaggio leggibile e causa tecnica utile senza dump di token o payload interi.

Eventi: scansione avviata/conclusa, progresso aggregato, ricerca e match, chiamata fonte con durata/esito/retry, snapshot/preflight, scrittura/spostamento, conflitto, undo, pruning, ripresa dopo crash e autenticazione fallita senza segreti. Errori per file e sommari per batch; debug per dettagli molto verbosi, non milioni di righe identiche a livello info.

operation_id, batch_id e file_id sono campi dei log, non label Loki. Label proposte solo per servizio, ambiente e livello. Raccolta e dashboard sono esterne; il prodotto fornisce esempi di eventi e indicazioni per il collector. Percorsi e titoli non necessari sono evitati di default.

## 14. Prototipo prima del prodotto reale

Il prossimo artefatto è una UI Svelte funzionante con un livello dati simulato, chiaramente indicato. Non è il motore Go e non accede ai file dell'utente. Il contenitore finale resta quello definito sopra; la modalità di avvio del prototipo viene fissata nel suo piano.

Copertura richiesta:

- login dimostrativo, elenco e filtri, selezione multipla anche attraverso pagine;
- dati sintetici rappresentativi di album, singoli, compilation, bootleg, Unicode, tag mancanti e nomi lunghi;
- match con più fonti, alternativa manuale, fingerprint simulato e assenza di risultati;
- editor singolo e bulk con campi misti, priorità degli override manuali e cover incorporata simulata;
- pattern di rinomina, destinazione piatta, collisione fra due file e campo mancante;
- anteprima, applicazione con progresso, successo parziale, errore di fonte/file e annullamento;
- storico/undo, scadenza per quota e conflitto con un file modificato esternamente;
- ripristino dello stato simulato dopo refresh nello stesso browser;
- tutti i flussi principali su telefono.

Il dataset del prototipo può generare in modo deterministico 100.000 righe logiche, conservando in memoria solo la pagina e le modifiche. Il conteggio sintetico non è un benchmark di scansione o tagging reali.

Esclusi dal prototipo: credenziali reali, API esterne, fingerprint reale, scrittura di audio, reale autenticazione sicura e consumo del motore Go. L'emulazione non viene annunciata come implementazione di questi aspetti.

### Approvazione e iterazione

1. Approvazione di questo documento per il perimetro del prototipo.
2. Piano e costruzione del prototipo, con verifica visiva e funzionale.
3. Prova dell'utente e aggiornamento delle specifiche.
4. Approvazione delle specifiche riviste, inclusi limiti effettivi delle fonti e matrice formati.
5. Piano dell'app reale e implementazione.

La UI del prototipo potrà essere riutilizzata soltanto dopo la revisione; il codice simulato non deve diventare accidentalmente un backend di produzione.

## 15. Verifiche e accettazione

### Prototipo

L'utente completa da desktop e telefono: selezione di più file, scelta di un match alternativo, personalizzazione del titolo di un bootleg, cambio cover, rinomina con pattern, gestione di un conflitto, applicazione e undo. I dati simulati restano coerenti dopo refresh. Un'operazione non modifica i file non selezionati e un campo bulk non toccato non cancella dati diversi.

### Prodotto reale

- Parità del core Go con fixture beets fissate, inclusi ranking e assegnazione album.
- Round-trip di tag/cover per ogni formato dichiarato scrivibile, preservazione dei tag non toccati e dell'audio.
- Test su campioni riproducibili di file grandi, Unicode, più cover, metadati insoliti e file non validi.
- Prova di autenticazione, accessi negati, CSRF, traversal e download immagini non fidati.
- Prova di crash nei passaggi critici, spazio insufficiente, spostamento cross-filesystem, collisione tardiva, quota undo e modifica esterna.
- Test di una lavorazione parziale e undo dopo riavvio, con risultato per file.
- Prove di integrazione opt-in con credenziali reali per ciascuna fonte: una fixture non dimostra disponibilità della piattaforma.
- Misura di memoria e reattività con 100.000 record, browser mobile e processi ausiliari inclusi.
- Avvio Compose, volumi persistenti, configurazione delle fonti e log validi per il collector Loki.

## 16. Decisioni lasciate al piano e verifiche aperte

Versioni di Go/Svelte/strumenti, commit beets preciso, driver SQLite, librerie di lettura/scrittura tag, formato snapshot, protocolli interni e strategia fingerprint saranno scelti con uno spike mirato dove necessario. Nessuna di queste scelte può ridurre il perimetro richiesto senza segnalarlo.

Restano da verificare: accesso effettivo alle quattro fonti e uso delle cover, chiave fingerprint, matrice formati estesa, caratteristiche del reverse proxy, volumi/dischi reali e consumi sul mini PC. Queste verifiche non bloccano il prototipo simulato, ma bloccano le corrispondenti promesse dell'app finale.

## 17. Riferimenti consultati

- Beets, distanze: https://github.com/beetbox/beets/blob/master/beets/autotag/distance.py
- Beets, matching/assegnazione: https://github.com/beetbox/beets/blob/master/beets/autotag/match.py
- Spotify, quota modes: https://developer.spotify.com/documentation/web-api/concepts/quota-modes
- Spotify, cambiamenti Development Mode 2026: https://developer.spotify.com/documentation/web-api/tutorials/february-2026-migration-guide
- MusicBrainz, API e identificazione: https://musicbrainz.org/doc/MusicBrainz_API
- MusicBrainz, limiti: https://musicbrainz.org/doc/MusicBrainz_API/Rate_Limiting
- Svelte, compilazione componenti: https://svelte.dev/docs/svelte/overview
- Vite, build statica: https://vite.dev/guide/static-deploy.html

Spotify e MusicBrainz consultati anche tramite Context7. Context7 non ha restituito riferimenti ufficiali idonei per Deezer e Discogs; il portale Deezer è raggiungibile, mentre la documentazione Discogs ha restituito 403 in questa sessione. Nessuna conclusione di indisponibilità deriva da questi soli esiti.
