# Piano per il prodotto completo willem

Willem sarà un’app personale per identificare, correggere e organizzare circa 100.000 tracce. L’interfaccia di riferimento è il prototipo corrente al commit `dad9a45`, con il tema On Air Acid Mint documentato in `DESIGN.md`. Le specifiche più recenti e il comportamento del prototipo risolvono le differenze con le specifiche precedenti. Il perimetro comprende l’intero flusso reale, dalla scansione al ripristino di una modifica.

## Piani eseguibili

La [specifica approvata](../specs/2026-11-18-willem-product-design.md) governa questi quattro piani. Il piano di ricerca e quello delle scritture condividono indice e modelli. Il rilascio richiede il completamento di entrambi.

1. [Servizio, indice e interfaccia reale](2026-11-18-willem-foundation.md)
2. [Fonti, fingerprint e porting beets](2026-11-18-willem-matching.md)
3. [Tag, spostamento, ripresa e undo](2026-11-18-willem-file-operations.md)
4. [Collaudo e rilascio in produzione](2026-11-18-willem-release.md)

## Architettura

Un servizio Go con SQLite serve l’API e la UI Svelte compilata. Docker Compose avvia il servizio sul mini PC Linux con tre percorsi distinti per Inbox, Music library e dati persistenti. La UI riusa componenti, stili, icone e interazioni del prototipo. Il servizio gestisce autenticazione, file, indicizzazione, ricerche, bozze, impostazioni e storico. Il prototipo rimane riproducibile come riferimento con dati sintetici. Le bozze e lo storico sintetici restano nella demo.

Ambiente previsto: Ubuntu 26.04 LTS, 16 GB di RAM, una cartella Inbox e una Music library. L’endpoint remoto è ancora da predisporre. Sviluppo e collaudo locale possono procedere. Percorsi, mount, architettura del mini PC e spazio libero si rilevano al momento del collaudo. I dati interni dell’app avranno un volume persistente dedicato, oltre alle due cartelle audio.

Il basso consumo di RAM, CPU e I/O è un requisito anche sul mini PC da 16 GB. Le query, le cache e le code di lavoro avranno dimensioni limitate. La scansione sarà incrementale. Scritture e fingerprint saranno elaborati un file alla volta come impostazione iniziale. Gli aggiornamenti di avanzamento saranno aggregati e si fermeranno quando termina il lavoro.

Le fasi seguono le dipendenze tecniche. La verifica delle fonti e quella dei formati possono iniziare insieme e proseguire mentre si costruiscono indice e interfaccia. La consegna completa comprende tutti i blocchi qui sotto.

## 1. Verificare formati, fonti e ambiente

- Provare i candidati per la lettura e la scrittura di MP3, FLAC e M4A. Verificare tag multivalore, campi sconosciuti, copertine, identificativi delle fonti, audio invariato e ripristino dei metadati. MP3, FLAC e M4A sono obbligatori. WAV va indicizzato e verificato separatamente per la scrittura. Valutare anche Ogg Vorbis, Opus e AIFF per definire la matrice finale. L’interfaccia segnala i formati individuati che possono essere solo consultati.
- Verificare con documentazione ufficiale e richieste reali le possibilità di ricerca e accesso alle cover per MusicBrainz, Spotify, Deezer e Discogs, con i relativi permessi e limiti. Verificare Chromaprint/AcoustID e Cover Art Archive. Registrare le operazioni provate per ciascuna fonte. Se una fonte richiesta risulta inaccessibile, documentare il motivo e concordare l’esito prima di considerare il requisito soddisfatto.
- Fissare la versione di beets da usare come riferimento, la sua licenza e le fixture di confronto. Scegliere le dipendenze a partire dai risultati delle prove. Rilevare architettura del mini PC, memoria, volumi e modalità di accesso HTTPS per la verifica finale.

## 2. Costruire indice, API e autenticazione

- Configurare i tre percorsi e la persistenza. Scandire ricorsivamente l’Inbox e indicizzare la cartella finale piatta, anche se contiene già file. Supportare scansione all’avvio e nuova scansione su richiesta, rilevando aggiunte, variazioni e rimozioni. Risolvere gli ID sul server dentro le radici autorizzate e verificare i percorsi anche prima di ogni scrittura.
- Implementare migrazioni SQLite, interrogazioni ordinate e filtrate a finestre limitate, conteggi, filtri combinabili e selezione esplicita o per tutti i risultati. Rendere stabile sul server l’ambito di una lavorazione al momento della conferma. Conservare le bozze, le approvazioni, le viste salvate e le impostazioni tra sessioni.
- Aggiungere un account locale con password, sessioni, logout, scadenza, limiti ai tentativi, protezione CSRF e cookie sicuri dietro HTTPS. Proteggere API e risorse audio correlate. Tenere i segreti delle fonti nella configurazione del servizio.

## 3. Collegare l’interfaccia del prototipo

- Riutilizzare tema On Air Acid Mint, tipografia, layout, stati e controlli. Conservare UI in inglese, modalità chiara e scura, editor affiancato su desktop e vista dedicata su telefono. Usare gli stessi componenti per indicare autenticazione, scansione, disponibilità delle fonti e risultati reali.
- Collegare Inbox e Music library con lista continua, ricerca, filtri, ordinamenti, viste salvate, selezione anche fuori filtro e ripristino della posizione. Verificare Indietro, Avanti e ritorno da anteprima ed editor.
- Collegare editor singolo e bulk, azioni per riga, Previous/Next, Save & next, revisione per album o cartella, confronto dei possibili duplicati fra le due liste e caricamento e visualizzazione delle cover. Conservare il contesto della selezione e distinguere i campi misti da quelli modificati. Il confronto dei duplicati è informativo.
- Conservare Review move e Preview changes. In Inbox, mostrare differenze, approvazioni e blocchi prima della conferma. Consentire approvazione singola anche per tag manuali e approvazione collettiva delle proposte idonee. Modificare tag, cover o candidato richiede una nuova approvazione. La correzione del solo nome la conserva. In Music library, consentire correzioni successive a tag e cover e rinomina esplicita.

## 4. Implementare ricerca e matching

- Integrare le quattro fonti con configurazione, normalizzazione, gestione degli errori e delle indisponibilità per fonte, rate limit, timeout, retry e cache limitata. Validare cover scaricate e caricate per tipo, dimensioni e provenienza. Rendere la ricerca in background riprendibile e annullabile, con esiti per traccia o gruppo.
- Usare tag, durata, nome file, cartella e identificativi come indizi. Calcolare l’impronta come fallback o su richiesta. Mostrare fonte, similarità, durata, release, avvisi di versione e differenze. Consentire ricerche alternative, correzioni dell’abbinamento per album e override manuali dopo il match.
- Portare in Go la logica di similarità di beets e confrontarla offline con l’upstream fissato per distanze, penalità, ranking e assegnazione tracce. Coprire titoli Unicode, featuring, remix e live, dati mancanti, compilation, album incompleti e pareggi.

## 5. Implementare scrittura, ripresa e undo

- Generare sul server l’anteprima con valori precedenti e proposti, cover, nome e destinazione. Validare il pattern di rinomina, rilevare collisioni, revisioni obsolete e file esclusi. Alla conferma verificare di nuovo identità del file e disponibilità della destinazione. Lo spostamento riguarda solo i file approvati e validi.
- Applicare tag e cover incorporata, mantenendo audio, estensione e metadati non modificati. Registrare lo snapshot di undo prima di ogni mutazione e riconciliare il journal al riavvio. Usare file temporanei e verifica della scrittura. Fra filesystem diversi, verificare la copia prima di rimuovere la sorgente. Una destinazione occupata produce un conflitto senza sovrascrittura.
- Gestire operazioni in background con progresso, arresto fra file, ripresa dopo riavvio, esiti parziali e accesso alla traccia fallita da History. Il nuovo tentativo apre l’anteprima dei soli file falliti, usando le bozze correnti.
- Implementare undo persistente con tetto di 5 GB decimali per snapshot e storico attribuibili all’undo. Prenotare spazio prima della prima mutazione del batch. Rimuovere le operazioni concluse più vecchie quando serve spazio. Ripristinare tag, cover, nome e posizione, oltre alla bozza approvata dopo l’undo di uno spostamento. Segnalare revisioni o percorsi in conflitto. Lo storico conserva metadati e cover, senza copie integrali delle tracce.

## 6. Collaudare il prodotto completo

- Eseguire test di andata e ritorno per ogni formato dichiarato scrivibile. Verificare che lo spostamento, le scritture e l’undo preservino l’audio e i metadati non toccati. Provare collisioni tardive, spazio esaurito, interruzioni durante i passaggi critici, ripresa dopo riavvio, movimenti fra filesystem, modifiche esterne, quota e tentativi ripetuti.
- Collaudare accessi e sessioni, isolamento dei percorsi, risorse di libreria e limiti per le immagini. Eseguire le prove delle fonti con credenziali configurate e verificare sia il successo sia il comportamento quando una fonte è indisponibile.
- Confrontare l’app e il prototipo in chiaro e scuro, a 360, 390, 768 e 1440 px, anche con mouse, tastiera e touch. Verificare contenimento dello scroll, focus, dialog delle cover, recupero del contesto e flusso completo dalla selezione all’undo.
- Misurare sul mini PC RAM, CPU, I/O su disco e reattività con 100.000 record, sia a riposo sia durante scansione, fingerprint e scrittura. Usare copie di tracce rappresentative e includere i processi ausiliari nelle misure. Obiettivi iniziali da validare: memoria entro 256 MiB a riposo dopo l’indicizzazione, picco entro 512 MiB durante una lavorazione seriale e attività CPU e disco prossime allo zero a riposo. Documentare hardware, dataset e misure. Se i consumi superano gli obiettivi, individuare la causa e ridurre i consumi prima di rivedere i limiti.
- Completare da desktop e telefono un ciclo reale di ricerca o correzione manuale, approvazione, spostamento, modifica dalla Music library e undo dopo un riavvio. Provare anche un batch con esito parziale e una selezione oltre le righe caricate. Confermare la matrice dei formati e l’accesso alle fonti richieste, registrando gli eventuali cambi di perimetro concordati.

## 7. Preparare il rilascio in produzione

- **Distribuzione.** Generare da CI un’immagine versionata con dipendenze fissate e test eseguiti. Consegnare una configurazione Compose con servizio non privilegiato, soli volumi necessari e controllo di salute del servizio. Verificare l’avvio su una nuova installazione del mini PC e la ripartenza dopo un riavvio dell’host.
- **Accessi e segreti.** Verificare HTTPS dietro il proxy sul percorso di accesso effettivo, permessi dei volumi, sessioni e logout. Tenere `.env` e i campioni audio fuori dal contesto di build. Verificare che risposte, log e artefatti siano privi di credenziali, correggere le vulnerabilità critiche o alte applicabili e documentare come ruotare i segreti.
- **Aggiornamento e recupero.** Documentare come sospendere i batch, salvare in modo coerente SQLite e i file di stato dell’app, aggiornare e ripristinare una versione precedente con dati compatibili. Provare installazione pulita, aggiornamento dalla versione di collaudo e recupero da backup in un ambiente separato. Indicare come salvare a parte la raccolta musicale e come ripristinarla insieme allo stato dell’app quando serve.
- **Operatività.** Documentare installazione, permessi, mount, spazio per archivio, temporanei e storico, proxy e fonti. Verificare che Grafana/Loki riceva i log strutturati per errori di scrittura, ripresa dei batch e indisponibilità delle fonti. Provare la segnalazione di spazio insufficiente e confermare sul mini PC gli obiettivi di consumo della fase 6.
- **Licenze.** Includere la licenza MIT di willem nel rilascio. Conservare gli avvisi e le attribuzioni applicabili al porting di beets e alle dipendenze distribuite, registrando versione e licenza. Verificare i termini applicabili alle integrazioni e all’uso di metadati e copertine.
- **Accettazione del rilascio.** Far girare l’immagine finale sul mini PC con volumi di prova separati e completare da desktop e telefono il ciclo fino all’undo dopo un riavvio. Registrare versione, esiti del collaudo, misure e prova di ripristino prima di montare la raccolta principale. L’accesso remoto entra in esercizio dopo la verifica dell’endpoint HTTPS.

## Cosa serve da parte tua

| Quando | Cosa serve |
| --- | --- |
| Sviluppo iniziale | I materiali sono già nel repository. Per indice, interfaccia e primi test si possono generare localmente tracce e metadati di prova. |
| Collaudo sui tuoi file | Copie rappresentative in MP3, FLAC e M4A, con qualche WAV se disponibile, in `.local/audio-samples/`, esclusa da Git. Sono utili un album in sottocartella, una compilation o un bootleg, una traccia con tag incompleti e una con copertina incorporata. |
| Verifica delle integrazioni | Un solo file `.env` nella radice del progetto, escluso da Git e leggibile dal proprietario. Compilare `SPOTIFY_CLIENT_ID`, `SPOTIFY_CLIENT_SECRET`, `DISCOGS_TOKEN` e `ACOUSTID_APP_KEY`. Le ricerche pubbliche MusicBrainz richiedono un User-Agent identificabile. Per Deezer verificare le modalità di accesso prima di richiedere credenziali. Il servizio leggerà i valori lato server durante le prove. |
| Collaudo sul mini PC | Accesso al mini PC o a un ambiente equivalente, architettura, percorsi e spazio libero dei volumi, e indicazione se Inbox e Music library sono su dischi o mount diversi. L’endpoint HTTPS serve al collaudo dell’accesso remoto. |
