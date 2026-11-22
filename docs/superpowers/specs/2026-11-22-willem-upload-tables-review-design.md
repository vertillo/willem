# Upload, tabelle e revisione in Willem

## Obiettivo

Caricare i file nella Inbox dal browser, lavorare sulle tracce dalla tabella e sapere sempre quando una modifica è una proposta, un’approvazione o una scrittura effettiva. Le etichette dell’interfaccia restano in inglese. Il disegno riguarda Willem in produzione e usa i componenti condivisi dove il prototipo può rappresentare lo stesso comportamento.

## Approcci

Per le azioni di gruppo abbiamo considerato un’intestazione stabile con **Actions** nell’ultima colonna e un’intestazione contestuale che mostra direttamente le azioni quando si selezionano tracce. La seconda riduce i clic per agire ma mette temporaneamente da parte i controlli per ordinare. È stata scelta l’intestazione stabile per poter ordinare anche durante la selezione.

Per il caricamento è stata confermata una pagina dedicata con un’unica destinazione. Per la revisione è stato confermato che, esaurite le approvazioni, si resta sul riepilogo con **Move to Music library** in evidenza.

## Upload

- La navigazione contiene **Upload**. La pagina offre selezione multipla tramite file picker o trascinamento e un solo pulsante **Upload**. Mostra l’avanzamento e l’esito per file, poi offre **Open Inbox** se almeno un file è stato caricato. Su telefono si usa lo stesso file picker.
- La destinazione è la radice Inbox configurata. Si conservano i nomi dei file e si rifiutano nomi non validi, file non audio e nomi già presenti. I file nello stesso gruppo sono elaborati nell’ordine di selezione. Il primo file valido pubblicato con un nome occupa la destinazione e gli omonimi successivi risultano duplicati. Un errore parziale lascia disponibili i file riusciti.
- Accettare i formati riconosciuti e leggibili dall’indice. Le regole esistenti di scrivibilità determinano se una traccia caricata è lavorabile o marcata **Blocked**. Riutilizzare autenticazione e controlli di origine. Ricevere i file in streaming e pubblicare solo file completi verificati, senza esporre file temporanei allo scan. L’implementazione decide i limiti tecnici.
- Dopo un refresh durante l’upload, i file già pubblicati restano disponibili. L’utente può selezionare di nuovo i file incompleti e ricaricarli dall’inizio. L’esito del nuovo tentativo distingue i duplicati dai nuovi caricamenti.
- Le tracce riuscite entrano nell’indice automaticamente, anche se uno scan è in corso. Se l’indicizzazione non riesce, l’esito distingue un file già ricevuto da uno da ricaricare e indica come riprovare con **Scan folders**. Caricare un file non avvia ricerche, approvazioni o spostamenti.

## Inbox e Music library

- Rimuovere **More filters**, **Saved views**, i menu **Sort**, la barra di selezione e le azioni di gruppo fuori dalla tabella. Conservare i filtri rapidi attualmente visibili. All’aggiornamento ignorare i filtri avanzati salvati dal browser così che nessun filtro invisibile limiti la tabella. I record di viste salvate possono restare nel database per compatibilità con installazioni precedenti.
- L’intestazione della prima colonna contiene una checkbox a tre stati per i risultati del filtro corrente e mostra il conteggio quando c’è una selezione. Selezionare l’intestazione include tutti i risultati, anche quelli ancora fuori dal viewport. Deselezionarla agisce sui risultati del filtro corrente. **Actions** mostra **Clear selection** per svuotare l’intera selezione, **Find matches**, **Edit selected** e in Inbox **Review move**. Il conteggio segnala le tracce selezionate fuori filtro. Il gruppo rimane lo stesso se cambia l’ordinamento. Le azioni per singola riga restano disponibili.
- Intestazioni con controllo azionabile anche da tastiera, indicatore di direzione e stato di ordinamento accessibile. L’ordinamento avviene sull’intero insieme prima della paginazione. Le parità hanno ordine deterministico, i valori mancanti restano in fondo in entrambe le direzioni e le selezioni restano associate agli ID. Una variazione di ordinamento riporta all’inizio dei risultati; il ritorno da una revisione conserva ordinamento e posizione.
- **Inbox:** Title, Artist, Album, Length, Status e **Added**. **Added** indica la prima indicizzazione in Inbox e parte dalla più recente. **Music library:** Title, Artist, Album, Year, Genre, Length e **Added to library**, con ordinamento iniziale per Title. **Added to library** indica la data del move registrato, se disponibile. Per file preesistenti o importati direttamente nella libreria la data resta sconosciuta. **Length** sostituisce **Time**. Tutte queste colonne sono ordinabili. L’implementazione può scegliere la disposizione mobile, garantendo l’accesso alle intestazioni e al menu Actions.

## Approvazione, scrittura e navigazione

- **Approve** aggiorna la bozza e la coda di revisione. Se resta una traccia idonea da approvare, la apre. Se nessuna rimane, chiude i dettagli delle tracce, porta il focus al riepilogo e mette in evidenza **Move to Music library** quando ci sono tracce pronte. Le tracce bloccate restano visibili con il motivo. Il conteggio considera l’intera anteprima, comprese le altre pagine.
- La conferma finale di **Move** o **Apply** avvia il job e riporta a Inbox o Music library, la raccolta da cui è partito il flusso. Se l’anteprima è stata aperta da link diretto, la raccolta è determinata dall’operazione. La pagina mostra avanzamento, esito e **View details** per aprire History. Un errore prima dell’avvio lascia l’anteprima aperta e recuperabile. Un esito parziale rende visibili le tracce riuscite e lascia disponibili le altre secondo le regole di retry esistenti.
- A job concluso, la lista e l’editor mostrano i tag e la cover della nuova revisione. Aggiornare la riga e la selezione al termine della scrittura e al rientro nella pagina se la scrittura è avvenuta nel frattempo. Include il ritorno da History e la riapertura di un editor dopo Apply. I dettagli dell’operazione e Undo restano in History.

## Cover ed editor

- La cover nel riepilogo in alto nell’editor proviene dal file indicizzato. La sezione cover mostra **In file** e **Proposed**. In Review move le intestazioni sono **In file** e **After move**. Una cover mantenuta apre la stessa immagine nelle due colonne. Una sostituzione apre l’immagine preparata che si intende scrivere. Una rimozione o una cover mancante è esplicita. Se il file cambia o l’immagine non si legge più, mostrare l’errore al posto di un’immagine presentata come originale.
- In Settings esporre un solo limite per le cover scaricate, **Maximum side (pixels)**. Ridimensionare le immagini che superano quel lato, mantenendo le proporzioni. Conservare le protezioni interne su trasferimento, decodifica e scrittura e accettare le impostazioni precedenti senza applicare il vecchio limite configurabile in byte. Il formato e la compressione sono scelte tecniche da verificare sui file supportati.
- Aggiungere **Paste image** nella sezione cover e accettare l’incolla da tastiera in quella sezione, preservando l’incolla di testo nei campi dei tag. Condividere validazione, salvataggio e precedenza manuale con **Upload image**. Se il browser non consente la lettura diretta degli appunti, mostrare l’opzione da tastiera se disponibile o il caricamento file.
- Mostrare l’esito del download vicino alla cover proposta. In caso di errore, **Cover unavailable**, **Retry**, **Use current cover** e le azioni di sostituzione devono chiarire come proseguire. La bozza segue le attuali regole di approvazione per download in attesa o fallito. Sistemare l’allineamento di **Change match** con i dettagli del match a larghezze desktop e mobile.

## Installazione e impostazioni

- La procedura principale costruisce dalla repo e usa il tag predefinito di Compose. Togliere dalla configurazione di esempio e dalla procedura iniziale l’obbligo apparente di impostare `WILLEM_IMAGE`. Mantenere l’override documentato come opzione per immagini già costruite, smoke test e rollback. Il percorso per generare l’hash deve funzionare con l’immagine predefinita.
- **Reset settings** ripristina, dopo conferma, i valori applicativi della schermata Settings come pattern dei nomi, fonti attive e lato massimo della cover. Si applicano di nuovo le regole di validità delle anteprime legate a impostazioni cambiate. Audio, indice, bozze, storico, undo e configurazione di installazione restano disponibili.
- Rimandare nuove integrazioni di metadati. Beatport è la prima candidata per il catalogo elettronico se l’accesso è disponibile. Apple Music resta una candidata generalista e Bandcamp un riferimento manuale.

## Verifica

- Continuare a eseguire le suite Go e JavaScript e lo smoke Compose. Aggiungere test di regressione dove la copertura esistente non arriva. Usare file di test e risposte controllate dei provider.
- In browser verificare il percorso Upload → Inbox → bozza → Review move → ultima approvazione → Move → Inbox → History → Undo. Coprire più file, duplicati, file invalidi, errore parziale, refresh durante il trasferimento e nuovo tentativo per file. Controllare che Approve da sola non scriva sui file e che Undo ripristini file e bozza in modo coerente.
- Verificare ordine nei due sensi su risultati paginati, date mancanti, selezione fuori filtro, ordinamento con selezione attiva e portata effettiva delle azioni di gruppo.
- In browser verificare il percorso Music library → modifica → Apply → Music library → riapertura dell’editor, con confronto di riga, editor e cover effettivamente incorporata. Includere sostituzione, rimozione, cover mantenuta, errore di download, retry, incolla, ridimensionamento e annullamento. Riprodurre il difetto segnalato con un originale e una proposta distinguibili.
- Verificare l’effetto del reset sui soli valori di Settings. Fare una review Impeccable su desktop e telefono, con attenzione a tastiera, focus, menu di gruppo, errori e allineamento. Chiudere le istanze Chrome MCP dedicate al termine e verificare che i processi siano terminati.
