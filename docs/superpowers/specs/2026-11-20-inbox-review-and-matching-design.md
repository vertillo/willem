# Scansione, matching e approvazione in Willem

## Obiettivo

Dalla selezione in Inbox, l’utente può cercare proposte, scegliere un match per ogni traccia, rivedere e approvare tutta la selezione e spostare i file in Music Library. Anteprima, selezione, storico e undo devono riflettere le operazioni effettivamente riuscite.

## Approcci

- **Intera selezione in Review move.** L’utente ha scelto questa opzione. Il pulsante indica quante tracce verranno incluse. La checkbox `Edit all` viene rimossa. Le modifiche dei tag in blocco si aprono dalla tabella con un’azione esplicita.
- **Due azioni, una per la traccia aperta e una per la selezione.** Rendono accessibili entrambi i flussi dall’editor, al costo di una decisione aggiuntiva a ogni revisione. Per rivedere una sola traccia si può partire da una singola selezione.

## Selezione, approvazione, storico e undo

- Aprendo l’editor dalla selezione, il contesto conserva tutte le tracce selezionate, comprese quelle fuori dal filtro visibile. Le frecce cambiano la traccia attiva. `Review move` usa sempre l’intera selezione valida. L’editor aperto dalla ricerca o dalla navigazione modifica solo la traccia attiva. Per cambiare un tag su tutta la selezione si parte dalla tabella con `Edit tags for N tracks`, che apre la modalità di modifica in blocco e mostra il conteggio. Scegliere una proposta aggiorna la bozza della traccia attiva.
- Presentare in anteprima il numero di tracce, quelle da approvare e gli impedimenti. Dopo l’approvazione di una traccia, aprire la prossima ancora da approvare, anche oltre la pagina corrente. Se sono terminate, lasciare visibile il riepilogo e il comando di conferma.
- Proposta da confermare: consentire lo spostamento parziale con un comando che indichi quante tracce approvate e valide verranno spostate, per esempio `Move 1 approved track`. Le altre restano selezionate in Inbox se sono ancora valide.
- Ricontrollare posizione, revisione ed esistenza del file prima dello spostamento. Riconciliare gli ID e il conteggio di Inbox dopo ogni aggiornamento dell’operazione. Conservare selezionate le tracce ancora valide che non sono state spostate. Segnalare i file diventati indisponibili durante la revisione e rimuoverli dalle selezioni di Inbox quando l’indice conferma che sono assenti o si trovano in Library.
- In History privilegiare artista e titolo finali per gli spostamenti riusciti, con il nome file finale come ripiego. Nei dettagli mostrare i valori precedenti e l’esito effettivo.
- L’undo ripristina file, tag e copertina e conserva la bozza di lavoro. La revisione ripristinata richiede una nuova approvazione, quindi la traccia torna in Inbox senza stato `Ready to move`.

## Scansione, durata e navigazione

- Portare `Scan folders` da Settings a Inbox e Music Library. Riutilizzare i job esistenti per aggiornare la cartella della pagina e mostrare progresso, esito ed eventuali errori. La scansione manuale è la scelta iniziale.
- Il file Badflite indicato ha una durata di circa 2:56 secondo ffprobe. Individuare la perdita del dato tra lettura e indicizzazione e recuperare i valori mancanti anche per file già indicizzati. Mostrare un trattino per durata sconosciuta.
- Assegnare URL alle pagine principali e ripristinarle al refresh e con Avanti/Indietro. Conservare l’origine usata dal browser, compreso l’accesso via Tailscale.

## Matching e metadati

- Dalla tabella, `Find matches` avvia la ricerca sull’intera selezione e apre `Matches` sulla prima traccia. Mostrare progresso, errori e risultati disponibili per la traccia attiva. Resettare `Search another match` quando cambia la traccia attiva; impedire a una risposta precedente di rimpiazzare i risultati della nuova traccia.
- Impeccable è l’unico riferimento per UI/UX. Integrare i metadati della proposta, la fonte e la copertina in una riga coerente. Link esterno, apertura della copertina e applicazione della proposta sono azioni distinte con etichette accessibili.
- Aggiungere `Paste track link` per recuperare una proposta prima della conferma. Accettare gli URL dei provider integrati tramite riconoscimento dei domini e lookup per ID. Usare gli identificativi disponibili per recording o release quando il catalogo non offre un URL per traccia, con scelta esplicita se il risultato è ambiguo. Gestire URL non supportati e risorse non disponibili.
- Spotify rimane un riferimento secondo la configurazione attuale di Willem. Dichiararlo nella riga della proposta e nella risposta al link, con attribuzione e collegamento alla fonte. Applicare i tag dalle fonti già abilitate a proporli.
- Usare le frecce e il contatore al posto di `Review one track`. Offrire il matching album come azione esplicita e spiegare che mappa le tracce sulle posizioni della pubblicazione. Conservare l’editing dei tag delle tracce dello stesso album come azione esplicita dell’album. Rimuovere `Review source folder` dall’editor.

## Copertine

- Distinguere cover corrente, cover di riferimento del provider e cover destinata al file. La scelta dei tag da una fonte lascia la copertina corrente finché l’utente sceglie esplicitamente una cover incorporabile o carica un file. Mantenere il comportamento per fonte documentato in `docs/provider-capabilities.md`. Un match Deezer mostra quindi l’artwork della fonte a confronto con quello che finirà nel file.
- Mostrare nel popup l’originale o la migliore risoluzione disponibile dalla fonte. In Settings esporre lato massimo in pixel e peso massimo in MB per le copertine scaricate da incorporare. Applicare i limiti alla copia destinata al file e usare la stessa immagine in Review move. Il piano d’implementazione sceglierà valori predefiniti compatibili con i limiti già applicati dal server.
- Dopo la scrittura, Music Library mostra la copertina effettivamente incorporata. Le tracce già spostate si possono correggere dall’editor della libreria con una copertina locale o una fonte incorporabile.

## Verifica e ordine

Prima correggere i confini di selezione, approvazione, spostamento, History e undo. Poi completare scansione, recupero della durata e navigazione. Infine rifinire matching, link, gruppi e copertine. Verificare il flusso con tre tracce e match diversi, approvazione singola, spostamento parziale, ritorno in Inbox, nuovo tentativo e undo. Verificare inoltre il file Badflite e il caso The Way Out se i file e le proposte sono disponibili. Dopo ciascuna implementazione, affidare la review indipendente a GPT-6.2 Sol con ragionamento high.
