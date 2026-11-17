# willem — revisione della libreria e del flusso metadati

Stato: approvato dall’utente il 17 novembre 2026 per il prototipo completo. Layout A e palette Argento confermati. L’utente ha richiesto il piano prima dell’implementazione.

## Intento e perimetro

Rendere il prototipo una prova completa del lavoro sulla propria libreria musicale: trovare le tracce, cercare un match o modificare manualmente i metadati, controllare le conseguenze, applicare e annullare. La versione attuale implementa soltanto elenco, filtri e selezione; il suo vicolo cieco dopo la selezione deve sparire.

Questa revisione riguarda il prototipo simulato e aggiorna le decisioni UX della specifica `2026-11-16-audio-tagger-design.md`. Per tutto ciò che non cambia esplicitamente qui, quella specifica resta il riferimento, comprese le garanzie sulle scritture e il futuro servizio Go/SQLite. In caso di conflitto sulle decisioni qui trattate, prevale questa revisione dopo l’approvazione.

L’utente ha confermato che “libreria musicale” non aggiunge attività alle funzioni già previste: niente player, streaming, playlist o nuove funzioni di catalogo. UI in inglese; desktop e telefono; light e dark mode.

## Approcci considerati e scelta

- **A — libreria ed editor affiancati, scelto.** La raccolta rimane visibile mentre si corregge una traccia. Favorisce il passaggio fra tracce; richiede una gerarchia dei campi e una revisione più ampia prima di applicare. Sul telefono l’editor diventa una vista dedicata.
- **B — editor e revisione sempre in una vista dedicata.** Più spazio per campi e confronto, con più passaggi per tornare alla raccolta. Non scelto come struttura desktop principale. Il confronto prima/dopo resta parte del flusso A.

Le palette precedenti sono state scartate. Nell’ultimo confronto sono state proposte Oltremare, Corallo, Bosco e Argento; l’utente ha scelto **Argento**. Il giallo è parte della palette, senza l’obbligo di dominare la superficie.

## Libreria e lista continua

La vista principale si chiama **Music library** e rappresenta tutta la raccolta, inclusi i file già elaborati. Inbox e Processed sono filtri di posizione/stato, non librerie separate; una traccia elaborata resta visibile e modificabile.

La tabella riprende la leggibilità delle playlist Spotify: righe compatte, cover, titolo con artista sotto, album, durata e stato. I dati tecnici e il percorso completo sono raggiungibili nell’editor, senza appesantire ogni riga. Il formato resta filtrabile e visibile nei dettagli. Non si introducono pulsanti play o funzioni playlist.

Niente paginazione visibile: lo scorrimento carica automaticamente altri risultati, con stato di caricamento, fine elenco ed errore con riprova. Ricerca o filtri ricominciano dall’inizio; il ritorno dall’editor mantiene posizione e selezione. Per accessibilità è disponibile anche un comando esplicito Load more come alternativa allo scorrimento automatico. Il numero totale dei risultati rimane visibile.

La lista continua non autorizza a caricare tutte le 100.000 tracce nel browser. L’app reale userà richieste limitate e render di una finestra di righe. Il prototipo dimostrerà caricamento progressivo e continuità usando dati sintetici; una verifica separata con dataset sintetico esteso controllerà che il DOM resti limitato. Non costituisce un benchmark del backend futuro.

## Selezione e azioni

Aprire il titolo di una traccia mostra il suo editor; le checkbox servono alla selezione multipla. Le due azioni sono distinguibili anche da tastiera e touch. Con una selezione sono disponibili azioni nominate **Find matches** ed **Edit tags**, con conteggio esplicito e possibilità di cancellare la selezione.

Si possono selezionare le righe caricate o tutti i risultati filtrati. Quest’ultima scelta comprende anche le righe non ancora caricate. Il conteggio segnala eventuali selezioni fuori dal filtro corrente. Le scritture riguardano soltanto l’ambito mostrato nella conferma finale. Nell’app reale “tutti i risultati” rimane uno scope gestito dal backend, senza scaricare tutti gli ID.

Il prototipo mantiene la selezione al cambiare dei filtri. Proposta del progettista: tornare alla lista conserva le bozze; prima di un reset che le elimina si richiede una scelta esplicita. Il piano può scegliere la struttura interna senza cambiare questi comportamenti.

## Flusso completo da provare

1. Aprire una traccia o selezionare più tracce; entrare direttamente nell’editor manuale oppure cercare match.
2. Vedere candidati simulati con fonte, punteggio di similarità, versione e durata; scegliere un’alternativa o cercarla testualmente. Nessun punteggio è presentato come probabilità. Fonti non disponibili e assenza di risultati hanno stati espliciti.
3. Correggere i campi previsti nella specifica originale, anche senza match. Un titolo personalizzato per un bootleg resta un override manuale; cambiare candidato non lo cancella implicitamente. Durata e versione diverse restano visibili.
4. Scegliere o caricare una cover dimostrativa, confrontandola con quella corrente. La cover sarà incorporata nel file simulato; niente file immagine laterali nella libreria.
5. Per modifiche bulk, mostrare i valori misti: un campo non toccato conserva il valore di ogni file; cancellare è un’azione esplicita. Il candidato di una traccia non viene copiato implicitamente alle altre. Restano previste modalità album/singoli e gestione di album incompleti.
6. Controllare prima/dopo per tag, cover, nome e percorso finale secondo il pattern scelto. Mostrare campi mancanti, nomi duplicati, formati non scrivibili e file esclusi. Il conflitto non viene risolto sovrascrivendo o aggiungendo suffissi silenziosi.
7. Confermare esplicitamente l’applicazione ai file applicabili. Vedere progresso, risultati per file, interruzione e applicazione parziale simulati; un refresh conserva lo stato della lavorazione.
8. Aprire History, vedere i risultati e annullare l’ultimo batch coperto dallo storico. La simulazione comprende quota di 5 GB, rimozione dei batch più vecchi e undo non disponibile quando lo snapshot non esiste più.

L’anteprima prima/dopo può occupare una superficie più ampia dell’editor affiancato: la scelta A non obbliga a comprimere la conferma in una colonna stretta. Le impostazioni già previste includono pattern di rinomina e fonti; non si aggiungono nuove preferenze non necessarie.

## Palette Argento

I valori scelti nel mockup diventano il punto di partenza, con eventuali aggiustamenti tecnici di contrasto senza cambiare la direzione:

| Ruolo | Light | Dark |
| --- | --- | --- |
| Sfondo | `#F5F7F9` | `#1B2229` |
| Superficie editor | `#FFFFFF` | `#26313B` |
| Navigazione | `#465564` | `#354653` |
| Testo principale | `#293745` | `#F0F4F8` |
| Testo secondario | `#576572` | `#BBC8D2` |
| Azione primaria | `#F5D239` | `#F5D239` |
| Testo su giallo | `#363019` | `#363019` |
| Selezione | `#E3EAF0` | `#354653` |

Il giallo evidenzia azioni principali e destinazione attiva nella navigazione. Le cover mantengono i loro colori. Verde identifica completamento, arancio richieste di attenzione e rosso errori, sempre con testo e altri segnali. Focus, bordi interattivi e hover devono rimanere percepibili in entrambi i temi; il solo giallo su bianco non basta come contorno di un controllo.

I quattro confronti e la scelta sono conservati nei mockup locali sotto `.superpowers/brainstorm/74157-1794931997/content/`; `palette-fresh-directions-v4.html` è la tavola scelta. Questi file sono materiale di confronto, non codice dell’app. Il design system esistente verrà aggiornato nell’implementazione alla scelta approvata.

## Accesso e porta

Una sola password: nessun campo username, registrazione o schermata di creazione account. Il prototipo usa una password dimostrativa dichiarata; non salva la password e non si presenta come autenticazione reale. La specifica di sicurezza originale resta valida per il futuro servizio reale, con una sola credenziale locale.

La porta dell’app è **1846**. Il piano deve coprire avvio di sviluppo e anteprima della build; se la porta è occupata non si passa silenziosamente a un’altra. Il successivo deployment dell’app reale dovrà esporre la stessa porta. Il server dei mockup di brainstorming è separato e temporaneo.

## Persistenza e limiti del prototipo

Conservare nel browser tema, filtri, selezione, bozze, tracce modificate, stato del batch e storico simulato. La versione dello stato va aggiornata: leggere la vecchia demo senza mantenere riferimenti a pagine non più esistenti, conservando tema e preferenze compatibili. Stato corrotto e storage indisponibile producono un recupero o un messaggio comprensibile, senza dichiarare salvataggi riusciti.

Il prototipo non legge audio reali, non contatta le fonti, non scrive tag sul filesystem e non dimostra l’autenticazione di produzione. Dati, candidati, cover e operazioni simulati sono dichiarati. I limiti di sincronizzazione fra schede del browser restano documentati; non si aggiunge un sistema multiutente.

## Superfici e dipendenze da aggiornare

- `prototype/src/App.svelte` e componenti collegati: login, navigazione, libreria, editor, confronto, operazioni, storico e impostazioni già previste.
- `src/lib/library.js` e relativi chiamanti: query, selezione e dataset; riusare il codice esistente dove applicabile.
- Moduli di editing e operazioni previsti dal piano precedente; `persistence.js` e fixture coerenti con bozze e storico.
- `app.css`, `tokens.css`, icone e cover dimostrative necessarie: palette e layout senza introdurre una libreria UI per comodità.
- Configurazione d’avvio/preview, README, test coinvolti, piano e specifiche aggiornati, `DESIGN.md` e descrizione della superficie.

Non si introducono backend o dipendenze speculative per completare la demo. Restano al piano la divisione esatta dei componenti, l’implementazione della finestra di righe, i dettagli della persistenza e l’ordine dei passi. Le API di libreria necessarie saranno verificate nella documentazione corrente durante il piano/implementazione.

## Verifica e accettazione

- Dalla selezione si raggiunge un’azione utile e si completa il percorso fino ad applicazione e undo, anche senza un match.
- Scorrimento senza pagine, caricamento/riprova/fine lista, selezione oltre le righe caricate e ripristino della posizione funzionano insieme; render limitato con dataset sintetico esteso.
- Bootleg con titolo personalizzato, cambio candidato, valori bulk misti, cover, nomi Unicode, conflitti, risultato parziale e refresh hanno verifiche mirate della logica.
- Nessuna modifica a tracce fuori dalla selezione confermata; nessuna applicazione prima della conferma.
- Uso completo con tastiera e touch; layout a 360, 390, 768 e 1440 px; editor mobile senza perdere contesto; controlli non coperti da toolbar o tastiera.
- Argento light/dark con contrasto verificato, selezione e focus leggibili, stati non basati solo sul colore.
- Accesso con sola password, stato demo ripristinabile e avvio/preview sulla porta 1846.
- Test pertinenti e build passano; verifica browser del percorso completo. Non si promettono consumi del futuro backend a partire dalla demo.

## Prossimo passaggio

Approvazione di questo documento, poi nuovo piano di implementazione che sostituisce le parti superate del piano del 16 novembre. Si completa il prototipo per la revisione dell’utente; il motore reale resta un progetto successivo, soggetto alle verifiche e all’approvazione già previste.
