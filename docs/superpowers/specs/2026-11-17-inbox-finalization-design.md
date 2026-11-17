# willem — Inbox e Music library

Stato: approccio in due passaggi scelto dall’utente. Specifica in attesa di approvazione.

## Obiettivo e perimetro

La Inbox è la coda di lavoro per le tracce nella cartella di ingresso. Music library mostra le tracce nella cartella finale. Il prototipo usa dati sintetici e simula tutte le scritture. Le regole sulle operazioni, sulla memoria e sullo storico del progetto restano vincolanti. Questa specifica aggiorna la [revisione UX precedente](2026-11-17-library-ux-design.md) per le decisioni descritte qui.

## Approcci

- **A. Flusso Inbox, poi strumenti di revisione.** Il primo passaggio permette di provare l’intero percorso di una traccia. Il secondo aggiunge le scorciatoie sulla base dello stesso flusso. L’utente ha scelto questo approccio.
- **B. Un aggiornamento unico.** Tutte le funzionalità sono disponibili alla prima prova, che comprende anche le interazioni di gruppo, il confronto duplicati e il recupero da History.

## Passaggio 1 — Inbox, Music library e finalizzazione

### Pagine, filtri e lista

- **Inbox** e **Music library** hanno voci distinte nella navigazione. La Inbox mostra lo stato di revisione. Music library mostra solo le tracce nella cartella finale e omette colonna e filtri di stato. Il filtro Location viene rimosso. Come scelta progettuale, la Inbox è il punto di ingresso iniziale e ciascuna pagina conserva filtri, ordinamento, selezione e posizione propri.
- Si riusano le tabelle compatte e l’editor affiancato del tema Argento. Sul telefono l’editor occupa lo spazio di lavoro. UI in inglese, supporto a tastiera, touch e temi light e dark. Aprire una traccia, annullare o salvare un edit e tornare dall’anteprima preserva il contesto della pagina. Se la traccia esce dai risultati, la posizione rimane ancorata alla riga vicina più adatta. Un cambio intenzionale di filtri o ordinamento riparte dall’inizio.
- Inbox mostra ricerca, stato e formato. **More filters** contiene sottocartella di origine, tag mancanti, cover mancante, fonte del match, intervallo di similarità e problemi di spostamento. Fonte e similarità si riferiscono alla proposta scelta. Gli ordinamenti aggiuntivi sono per arrivo più recente e per priorità di revisione.
- Music library mostra ricerca, artista e formato. **More filters** contiene album, anno, genere, cover mancante e data di finalizzazione. Si possono ordinare i risultati per titolo, artista, anno e finalizzazione recente. Le date mancanti nei dati precedenti restano sconosciute.
- La lista resta continua e a finestra limitata. I filtri si combinano e gli ordinamenti sono stabili. La ricerca conserva il supporto per titolo, artista, album e nome file. Il conteggio indica risultati totali, tracce selezionate ed eventuali selezioni fuori filtro. L’azione sulle tracce selezionate comprende anche le righe selezionate fuori filtro, dichiarate nel riepilogo. L’azione su tutti i risultati usa esclusivamente il filtro attivo.
- Le cover effettive sono pulsanti nella tabella, nell’editor e nell’anteprima. Aprono un dialog con immagine intera, proporzioni originali e dimensione adatta allo schermo. L’editor confronta cover attuale e proposta. Il dialog si chiude con **Close** o Esc e restituisce il focus al pulsante di origine, quando presente. I segnaposto restano statici.

### Due azioni distinte in Inbox

1. **Accept all proposals** approva le bozze nell’ambito selezionato. L’utente può estendere esplicitamente l’ambito a tutti i risultati filtrati, comprese le righe oltre la finestra caricata. Il riepilogo indica quali tracce verranno approvate e quante saranno saltate.
2. L’approvazione di gruppo usa il candidato già assegnato a ciascuna traccia dall’editor o dalla ricerca e conserva gli override manuali. I candidati con avvisi restano da rivedere. La revisione individuale permette di confermare esplicitamente un candidato con avviso oppure di approvare i tag esistenti o corretti a mano senza candidato. Approvare salva la decisione e la bozza nel prototipo. Le modifiche ai tag, alla cover o al candidato dopo l’approvazione richiedono una nuova conferma. L’approvazione è legata alla versione della bozza e ai metadati di partenza.
3. **Move to Music library** ha un ambito esplicito analogo. Apre l’anteprima di tag, cover, nome e percorso. Soltanto le tracce approvate e valide possono procedere. La conferma avvia in simulazione la scrittura dei tag e della cover nel file, la rinomina secondo il pattern o il nome personalizzato e lo spostamento nella cartella finale piatta. Ogni traccia riuscita sparisce da Inbox e compare in Music library.
4. Le tracce escluse o fallite restano in Inbox con il motivo. Rientrano fra i blocchi i conflitti di nome, i formati non scrivibili, i campi richiesti dal nome file e gli errori di scrittura. Nessuna sovrascrittura o aggiunta automatica di suffissi. Si possono confermare le sole tracce idonee anche se altre sono bloccate. Risultati, progresso, annullamento e ripresa dopo il ricaricamento seguono il comportamento dello storico simulato.

Gli stati visibili in Inbox sono **Needs review**, **Ready to move** e **Blocked**. Un avviso di revisione richiede un intervento esplicito e appare in **Needs review**. Un impedimento allo spostamento appare in **Blocked** con il motivo. Le collisioni fra nomi proposti che dipendono dalla composizione del gruppo sono segnalate nella sua anteprima. Una correzione aggiorna l’idoneità. La modifica del solo nome di destinazione conserva l’approvazione dei metadati.

### Interventi in Music library e storico

- Si possono modificare tag e cover di una traccia già finalizzata, a mano o partendo da un match come già previsto nell’editor, con anteprima e conferma. Il passaggio di approvazione per lo spostamento appartiene alla Inbox. Come scelta progettuale, il nome e il percorso rimangono quelli correnti salvo rinomina esplicita. Le modifiche nel catalogo non cambiano la data di finalizzazione.
- History distingue spostamenti e modifiche nella cartella finale. Undo riporta uno spostamento riuscito alla posizione originale con tag e cover precedenti. Come scelta progettuale, ripristina anche la bozza approvata per poter ripetere l’operazione. L’undo di una modifica nella cartella finale ripristina i dati e, se cambiato, il nome. Restano le verifiche contro revisioni obsolete e percorsi occupati e la quota di storico già prevista.
- Sessioni demo esistenti, bozze e storico vanno conservati. Le tracce sono assegnate alle pagine dalla posizione già salvata. Per le bozze precedenti prive di approvazione esplicita si riparte da **Needs review**, salvo blocchi. Le operazioni già avviate conservano il piano e il comportamento registrati.

## Passaggio 2 — Strumenti per lavorare più in fretta

- **Save & next** in Inbox salva la bozza senza approvarla e apre la prossima traccia da rivedere nell’ordine e nei filtri attuali. Alla fine dei risultati mantiene la bozza e mostra che la coda corrente è terminata.
- Le **viste salvate** memorizzano per pagina ricerca, filtri e ordinamento. Si possono salvare, riaprire, rinominare ed eliminare. Selezione e bozze restano indipendenti dalle viste.
- La **revisione per album o cartella** in Inbox mostra le tracce del gruppo e consente di selezionarle e modificare i campi comuni. Per album si riusa il flusso di associazione esistente, con posizioni mancanti e correzioni per singola traccia. Un gruppo non implica un’approvazione collettiva.
- Il **confronto dei possibili duplicati** mostra tracce candidate, anche fra Inbox e Music library, con durata, formato e percorso. Come punto di partenza, titolo e artista normalizzati individuano candidati e la durata aiuta a confrontare versioni. L’utente può aprire la traccia da conservare o lasciare l’altra in Inbox. Il confronto non cancella o sposta file.
- **History** collega ogni fallimento alla traccia nella pagina pertinente e conserva la possibilità di riprovare i soli file falliti. La nuova anteprima riparte dalle revisioni e dalle correzioni correnti e applica le stesse regole di approvazione del primo tentativo. Le tracce riuscite restano fuori dal nuovo tentativo.

## Verifica prima della consegna

- Provare su desktop e telefono apertura e chiusura dell’editor a metà lista, cambio pagina, ritorno dall’anteprima e dialog delle cover con tastiera.
- Verificare un gruppo misto con match approvabile, avviso, correzione manuale, traccia senza match e conflitto di nome. Approvare senza spostare, ricaricare, correggere, spostare le sole idonee e annullare. Verificare anche fallimento durante lo spostamento e ripresa.
- Verificare modifiche e rinomina esplicita dalla Music library, compatibilità con sessioni precedenti e selezione di risultati fuori dalla finestra visibile.
- Nel secondo passaggio, provare una vista salvata dopo il ricaricamento, una revisione per cartella e una per album, un confronto fra le due pagine e un nuovo tentativo da History dopo una correzione.
